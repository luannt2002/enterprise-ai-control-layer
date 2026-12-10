package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

type imageAnswerer struct {
	b     *bridge
	llm   *llmAnswerer
	urls  []string
	files []attachment

	conv      bool
	convBy    string
	next      answerer
	delegated bool
	fromRoom  map[string]bool
	label     string
	ok        bool
}

const imageCodePrompt = "Bạn đọc ảnh để lấy mã. Liệt kê mọi mã nguyên liệu, mã sản phẩm, mã có chữ và số (vd. dạng AB-123, AB123) thấy trong các ảnh, " +
	"mỗi dòng một mã, không giải thích, không đánh số. Không thấy mã nào thì trả lời KHÔNG CÓ."

func (a *imageAnswerer) ask(ctx context.Context, in inbound) (string, string, error) {
	cfg, t := a.b.cfg, turnOf(ctx)
	if a.conv {
		a.roomFiles(ctx, in)
		if len(a.files)+len(a.urls) == 0 {
			a.delegated = true
			t.do(func(t *turnLog) {
				t.Path, t.Why = pathOf(a.next), fmt.Sprintf("câu trỏ ngược (cụm %q) nhưng không có tệp của người hỏi trong cửa sổ phòng: đi như câu thường", a.convBy)
			})
			a.b.log.Info("hội thoại", "message_id", in.MessageID, "kết quả", "không có tệp trong cửa sổ phòng, đi như câu thường")
			return a.next.ask(ctx, in)
		}
	}
	result, cause := "dùng model", ""
	var total, fetchMS int64
	fileRunes := 0
	defer func() {
		var hosts []string
		for _, raw := range a.urls {
			if u, err := url.Parse(raw); err == nil && !slices.Contains(hosts, u.Hostname()) {
				hosts = append(hosts, u.Hostname())
			}
		}
		a.b.log.Info("ảnh", "message_id", in.MessageID, "số ảnh", len(a.urls), "số tệp", len(a.files), "ký tự tệp", fileRunes, "host", strings.Join(hosts, ","),
			"tổng byte", total, "ms tải", fetchMS, "kết quả", result, "lỗi", cause)
		t.do(func(t *turnLog) {
			if t.Err == "" && cause != "" {
				t.Err = result + ": " + cause
			}
		})
	}()
	t.do(func(t *turnLog) {
		t.Path, t.Why = "ảnh", fmt.Sprintf("%d ảnh, %d tệp kèm", len(a.urls), len(a.files))
	})
	if looksSecret(in.Question) || looksSecret(labeled(in)) {
		result = "bỏ qua: câu có chuỗi giống bí mật"
		return imageSecretAnswer, "", nil
	}
	select {
	case a.b.imageSlots <- struct{}{}:
		defer func() { <-a.b.imageSlots }()
	default:
		result = "hết chỗ tải ảnh"
		return "", "", errors.New("hết chỗ tải ảnh (IMAGE_MAX_INFLIGHT)")
	}
	start := time.Now()
	uris, n, err := a.b.img.fetch(ctx, a.urls)
	total, fetchMS = n, time.Since(start).Milliseconds()
	t.do(func(t *turnLog) { t.Images = len(a.urls) })
	if err != nil {
		result, cause = "tải ảnh lỗi", err.Error()
		return cfg.ImageFailReply, "", nil
	}
	text, system, note, effort := labeled(in), cfg.SystemPrompt, formatNote, ""
	a.label = cfg.ImageLabel
	if len(in.Context) > 0 {
		text = "Các tin người hỏi gửi ngay trước (cũ → mới):\n" + defuse(strings.Join(in.Context, "\n")) + "\n\n" + text
	}
	if len(a.files) > 0 || a.conv {
		system, note, effort = cfg.ExpertPrompt, expertFormatNote, cfg.FileEffort
	}
	if len(a.urls) > 0 {
		system += " " + cfg.ImagePrompt
	}
	var fileTexts []string
	if len(a.files) > 0 {
		system, a.label = system+" "+cfg.FilePrompt, cfg.FileLabel
		t.do(func(t *turnLog) { t.Path = "tệp" })
		left := maxFileRunes
		for _, f := range a.files {
			b, err := a.b.files.get(ctx, f.URL)
			s := ""
			var imgs [][]byte
			if err == nil {
				total += int64(len(b))
				s, imgs, err = extractText(ctx, b)
			}
			if err == nil {
				uris, err = fileImageURIs(uris, imgs, int64(cfg.ImageMaxBytes))
			}
			tf := turnFile{Name: f.FileName, Bytes: len(b), Images: len(imgs), Source: f.Relation}
			if a.fromRoom[f.MessageID] {
				tf.Source = "cửa sổ phòng"
			}
			if err != nil {
				tf.Err = err.Error()
				t.do(func(t *turnLog) { t.Files = append(t.Files, tf) })
				if a.conv {
					a.b.log.Warn("tệp phòng", "message_id", in.MessageID, "kết quả", "bỏ tệp lỗi", "lỗi", err.Error())
					continue
				}
				result, cause = "đọc tệp lỗi", err.Error()
				return fmt.Sprintf(fileFailReply, f.FileName, err), "", nil
			}
			s, cut := truncateRunes(strings.TrimSpace(s), left)
			left -= utf8.RuneCountInString(s)
			tf.Runes = utf8.RuneCountInString(s)
			t.do(func(t *turnLog) { t.Files = append(t.Files, tf) })
			cutNote := ""
			if cut {
				cutNote = fmt.Sprintf(" — CHỈ %d ký tự đầu, phần sau bị cắt", utf8.RuneCountInString(s))
			}
			text += fmt.Sprintf("\n\n[TỆP «%s»%s]\n%s\n[HẾT TỆP]", f.FileName, cutNote, s)
			fileTexts = append(fileTexts, s)
		}
		fileRunes, fetchMS = maxFileRunes-left, time.Since(start).Milliseconds()
		t.stage("tải + rút tệp", start)
	}
	haystack := append([]string{in.Question, strings.Join(in.Context, "\n")}, fileTexts...)
	eaisRoom := cfg.EAISRooms[strings.TrimLeft(in.ConversationID, "0")]

	addKho := func(codes []string, label string, path string) {
		qs := khoQueries(in.Question, fileTexts, codes...)
		ks := time.Now()
		block, ids, failed := khoBlock(a.b.khoFetch(ctx, qs), maxKhoRunes)
		t.stage("tra kho", ks)
		t.do(func(t *turnLog) { t.Given = append(t.Given, givenLog{IDs: ids}) })
		a.b.log.Info("kho", "message_id", in.MessageID, "số câu tra", len(qs), "số đoạn", len(ids), "câu lỗi", failed, "ms", time.Since(ks).Milliseconds(),
			"đoạn", strings.Join(ids, ","))
		if len(ids) > 0 {
			text += block
			haystack = append(haystack, block)
			system, a.label = system+" "+cfg.FileKhoPrompt, label
			t.do(func(t *turnLog) { t.Path = path })
		}
	}
	switch {
	case a.conv:
		system += " " + defaultConvPrompt
		a.label = defaultConvLabel
		if len(a.files) > 0 {
			a.label = defaultConvFileLabel
		}
		t.do(func(t *turnLog) {
			t.Path, t.Why = "hội thoại", fmt.Sprintf("câu trỏ ngược / đối chiếu / đính chính (cụm %q), tệp người hỏi trong cửa sổ phòng", a.convBy)
		})
		if len(a.files) > 0 && eaisRoom {
			addKho(a.imageCodes(ctx, in, uris), defaultConvKhoLabel, "hội thoại + kho")
		}
	case len(a.files) > 0:
		var codes []string
		if eaisRoom {
			codes = a.imageCodes(ctx, in, uris)
		}
		exam := examQuestions(fileTexts)
		want, back := wantsAnswers(in.Question), refersBack(in.Question, true)
		if len(exam) >= 3 && len(exam) <= maxExamQuestions && want && !back {
			ans, err := a.perQuestion(ctx, in, exam, codes, eaisRoom, text, system, effort, uris, haystack)
			if result = "trả từng câu"; err != nil {
				result, cause = "trả từng câu: mọi câu lỗi", err.Error()
			}
			return ans, "", nil
		}
		if len(exam) > 0 {
			a.b.log.Info("từng câu", "message_id", in.MessageID, "kết quả", "không", "số câu", len(exam), "đòi trả lời", want, "trỏ ngược", back)
			t.do(func(t *turnLog) {
				t.Why += fmt.Sprintf("; không trả từng câu: %d câu đánh số (cần 3–%d), đòi trả lời=%v, trỏ ngược=%v", len(exam), maxExamQuestions, want, back)
			})
		}
		if eaisRoom {
			addKho(codes, cfg.FileKhoLabel, "tệp + kho")
		}
	}
	parts := []contentPart{{Type: "text", Text: text}}
	for _, u := range uris {
		parts = append(parts, contentPart{Type: "image_url", ImageURL: &imageURL{URL: u}})
	}
	hist := a.llm.history(ctx, in)
	for _, h := range hist {
		haystack = append(haystack, h.Content)
	}
	ms := time.Now()
	ans, _, err := a.llm.askWith(ctx, in, modelCall{system: system, note: note, effort: effort, purpose: "trả lời"}, hist, imageMessage{Role: "user", Content: parts})
	t.stage("gọi model", ms)
	switch ans = strings.TrimSpace(ans); {
	case err != nil:
		result, cause = "model lỗi", err.Error()
		return cfg.ImageFailReply, "", nil
	case len(splitParts(ans)) == 0:
		result = "model rỗng"
		return cfg.ImageFailReply, "", nil
	}
	a.ok = true
	if len(a.files) > 0 || a.conv {
		if nums := unverifiedNumbers(ans, haystack...); len(nums) > 0 {
			if note := unverifiedNote(nums, len(uris) > 0); note != "" {
				ans += "\n\n" + note
			}
			t.do(func(t *turnLog) { t.Unverified = nums })
		}
	}
	t.do(func(t *turnLog) { t.Label = a.label })
	return a.label + "\n" + ans, "", nil
}

func (a *imageAnswerer) roomFiles(ctx context.Context, in inbound) {
	start := time.Now()
	fs, err := a.b.room.files(ctx, in, a.b.cfg.FileRoomWindow)
	turnOf(ctx).stage("tệp phòng DB", start)
	cause := ""
	if err != nil {
		cause = err.Error()
	}
	a.fromRoom = map[string]bool{}
	for _, f := range fs {
		a.fromRoom[f.MessageID] = true
	}
	all := append(slices.Clone(a.files), fs...)
	slices.SortStableFunc(all, func(x, y attachment) int { return strings.Compare(y.SentAt, x.SentAt) })
	var keep []attachment
	var ids, names []string
	for _, f := range all {
		if len(keep) == maxAttachments || slices.Contains(ids, f.MessageID) || f.FileName != "" && slices.Contains(names, f.FileName) {
			continue
		}
		keep, ids, names = append(keep, f), append(ids, f.MessageID), append(names, f.FileName)
	}
	slices.Reverse(keep)
	a.b.log.Info("tệp phòng", "message_id", in.MessageID, "cụm trỏ ngược", a.convBy, "tệp kèm", len(a.files), "tệp DB", len(fs), "giữ", len(keep), "lỗi", cause, "ms", time.Since(start).Milliseconds())
	a.files = keep
}

func (a *imageAnswerer) imageCodes(ctx context.Context, in inbound, uris []string) []string {
	if len(uris) == 0 {
		return nil
	}
	effort := ""
	if a.b.cfg.FileEffort != "" {
		effort = "low"
	}
	parts := []contentPart{{Type: "text", Text: "Liệt kê mã thấy trong các ảnh sau, mỗi dòng một mã."}}
	for _, u := range uris {
		parts = append(parts, contentPart{Type: "image_url", ImageURL: &imageURL{URL: u}})
	}
	start := time.Now()
	ans, _, err := a.llm.askWith(ctx, in, modelCall{system: imageCodePrompt, effort: effort, purpose: "mã từ ảnh"}, nil, imageMessage{Role: "user", Content: parts})
	turnOf(ctx).stage("mã từ ảnh", start)
	if err != nil {
		a.b.log.Warn("mã từ ảnh", "message_id", in.MessageID, "lỗi", err.Error())
		return nil
	}
	codes := codesIn(ans)
	if len(codes) > maxKhoCodes {
		codes = codes[:maxKhoCodes]
	}
	a.b.log.Info("mã từ ảnh", "message_id", in.MessageID, "số ảnh", len(uris), "số mã", len(codes), "mã", strings.Join(codes, ","), "ms", time.Since(start).Milliseconds())
	turnOf(ctx).do(func(t *turnLog) { t.ImageCodes = codes })
	return codes
}

func (a *imageAnswerer) delivered(in inbound, answer string) {
	if a.delegated {
		a.next.delivered(in, answer)
		return
	}
	if !a.ok {
		return
	}
	answer = strings.TrimPrefix(answer, strings.Join(splitAnswer(a.label), "\n\n")+"\n")
	for _, s := range []string{in.Question, labeled(in), answer, defuse(answer)} {
		if looksSecret(s) {
			return
		}
	}
	a.llm.delivered(in, answer)
}
