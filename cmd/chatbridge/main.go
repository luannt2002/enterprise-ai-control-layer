// chatbridge là cầu webhook: ứng dụng chat gửi câu hỏi (thành viên tag bot), cầu trả 202 ngay, hỏi một bộ trả lời ở nền rồi POST câu trả
// lời về callback_url. Hai bộ trả lời, chọn bằng EAIS_CHATBRIDGE_MODE: "llm" (mặc định — model qua giao thức chat completions, có lịch sử
// hội thoại trong bộ nhớ) và "eais" (POST /v1/ask của EAIS). Phòng trong EAIS_CHATBRIDGE_EAIS_ROOMS luôn đi "eais" trước (chỉ với MODE=llm);
// EAIS_CHATBRIDGE_EAIS_FALLBACK_LLM=1 thì phòng đó hỏi tiếp model khi EAIS trả lời "không có tài liệu / ngoài phạm vi" (cầu lai). Câu kèm ảnh ở phòng
// trong EAIS_CHATBRIDGE_IMAGE_ROOMS (mặc định rỗng = tắt) thì cầu tự tải ảnh và hỏi model với ảnh, kể cả phòng EAIS (đường ảnh). Cấu hình
// hoàn toàn từ biến môi trường (README.md cùng thư mục).
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const envPrefix = "EAIS_CHATBRIDGE_"

// Tắt: Shutdown HTTP (≤ shutdownHTTP, chờ handler đang chạy) rồi drain (≤ shutdownGrace, sau đó huỷ việc còn dở). Tổng tối đa ~20 giây.
const (
	shutdownHTTP  = 10 * time.Second
	shutdownGrace = 10 * time.Second
)

const defaultSystemPrompt = "Bạn là trợ lý AI trong một nhóm chat. Trả lời ngắn gọn, đúng trọng tâm, bằng tiếng Việt. " +
	"Không bịa thông tin; không chắc thì nói là không biết."

// defaultFallbackPrompt nối SAU lời dặn hệ thống (LLM_SYSTEM_PROMPT) ở lượt dự phòng của phòng EAIS. Viết chung: không tên khách, không ngành.
const defaultFallbackPrompt = "Câu hỏi này không có trong tài liệu đã nạp nên bạn trả lời bằng kiến thức chung; giữ nguyên vai và cách xưng hô đã dặn ở trên. " +
	"Trả lời đúng chuyên môn: nêu cơ chế hoặc nguyên nhân, và cách tự kiểm chứng. " +
	"Không bịa số liệu hay dữ kiện riêng của người hỏi hoặc tổ chức của họ: chỉ nêu điều thường gặp và nói rõ đó là tham khảo. " +
	"Câu hỏi thiếu ngữ cảnh (không rõ đang nói về cái gì) thì hỏi lại ngắn gọn thay vì đoán."

// defaultFallbackLabel đứng đầu câu dự phòng (dòng đầu của tin đầu).
const defaultFallbackLabel = "Kiến thức chung (không có trong tài liệu đã nạp) — cần kiểm chứng:"

// defaultCallOnlyReply: câu cầu tự trả khi câu hỏi chỉ là lời gọi bot (callOnly). Câu đó có thể đến từ một ảnh chỉ kèm tag bot, mà payload chưa
// mang ảnh: nói rõ là chưa xem được tệp kèm, không đoán nội dung.
const defaultCallOnlyReply = "Em đây ạ. Em chưa xem được ảnh hay tệp kèm theo — anh/chị gõ giúp em câu hỏi hoặc mô tả nội dung nhé."

// defaultImageRefReply: câu cầu tự trả khi câu hỏi trỏ tới ảnh / hình kèm theo (refersToImage) — payload chưa mang ảnh, hỏi kho hay model thì câu trả
// lời đoán nội dung ảnh. Chỉ xin mô tả HIỆN TƯỢNG và lúc xuất hiện; không xin công thức / tỉ lệ / số liệu nội bộ (mời gõ vào nhóm chat là sai).
const defaultImageRefReply = "Em chưa xem được ảnh trong tin nhắn nên chưa phân tích được. Anh/chị mô tả giúp em hiện tượng nhìn thấy trên mẫu " +
	"(ví dụ nhăn, rỗ, hố, chảy, nứt…) và xuất hiện lúc nào nhé."

// defaultImagePrompt nối SAU lời dặn hệ thống (LLM_SYSTEM_PROMPT) ở lượt có ảnh. Viết chung: không tên khách, không ngành.
const defaultImagePrompt = "Lượt này có kèm ảnh; các ảnh theo thứ tự gửi, cũ trước. Trước hết mô tả ngắn điều thật sự nhìn thấy trong ảnh, rồi mới trả lời câu hỏi. " +
	"Chỉ nói điều thấy được; không chắc vật gì thì nói là không chắc. Ảnh không đủ rõ để trả lời thì nói ảnh chưa đủ rõ và đề nghị chụp lại. " +
	"Không bịa số, mã hay chữ không có trong ảnh; chỗ không đọc rõ thì ghi [không rõ]. Không có câu hỏi thì mô tả ảnh rồi hỏi lại cần giúp gì."

// defaultImageLabel đứng đầu câu trả lời của lượt có ảnh (dòng đầu của tin đầu).
const defaultImageLabel = "Theo ảnh (không từ tài liệu đã nạp) — cần kiểm chứng:"

// defaultImageFailReply: câu cầu tự trả khi lượt có ảnh không đọc được ảnh (tải lỗi, sai loại, quá cỡ) hoặc model lỗi / rỗng — không bao giờ trả lời như thể
// không có ảnh.
const defaultImageFailReply = "Em chưa đọc được ảnh, anh/chị gửi lại ảnh gốc hoặc mô tả giúp em nhé."

// hostSuffix: một mục IMAGE_HOSTS — tên miền có ít nhất một dấu chấm (cấm hậu tố trần như "vn"), nhãn chữ / số / "-" không ở hai đầu.
var hostSuffix = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

type config struct {
	Addr          string
	Key           string          // khoá Bearer bên chat phải gửi
	CallbackHosts map[string]bool // "host:port" (chữ thường) được phép làm đích callback
	MaxInflight   int             // số worker hỏi bộ trả lời cùng lúc
	QueueSize     int             // trần hàng đợi việc đã nhận (202) chưa có worker; đầy thì 503
	Mode          string          // "llm" | "eais": bộ trả lời của phòng không nằm trong EAISRooms (có EAISRooms thì phải là "llm")
	EAISRooms     map[string]bool // conversation_id luôn đi EAIS trước (lỗi thì câu bận, KHÔNG BAO GIỜ rơi về model)
	// EAISFallbackLLM: phòng EAIS hỏi tiếp model khi EAIS trả lời "không có tài liệu / ngoài phạm vi" (cầu lai; cần EAISRooms, tức MODE=llm)
	EAISFallbackLLM bool
	FallbackPrompt  string // nối sau SystemPrompt ở lượt dự phòng
	FallbackLabel   string // nhãn đầu câu dự phòng
	CallOnlyReply   string // câu trả khi câu hỏi chỉ là lời gọi bot (không hỏi EAIS / model)
	ImageRefReply   string // câu trả khi câu hỏi trỏ tới ảnh kèm theo (không hỏi EAIS / model)
	// Đường ảnh (KO-17): lượt có attachments kind=image ở phòng trong ImageRooms (kể cả phòng EAIS) — cầu tải ảnh, hỏi model với ảnh. Rỗng = tắt.
	ImageRooms       map[string]bool
	ImageHosts       []string // hậu tố host được tải ảnh (chữ thường); không có mặc định trong mã
	ImageMaxBytes    int      // trần byte ảnh của MỘT lượt (mọi ảnh cộng lại)
	ImageMaxInflight int      // số lượt có ảnh chạy cùng lúc (RAM)
	ImagePrompt      string   // nối sau SystemPrompt ở lượt có ảnh
	ImageLabel       string   // nhãn đầu câu trả lời của lượt có ảnh
	ImageFailReply   string   // câu trả khi không đọc được ảnh hoặc model lỗi / rỗng

	LLMURL       string // <BASE_URL>/chat/completions
	LLMModel     string
	LLMKey       string // tuỳ chọn
	SystemPrompt string
	MaxTokens    int // 0 = không gửi max_tokens
	HistoryTurns int

	EAISURL    string // <EAIS_URL>/v1/ask
	EAISToken  string
	ConvPrefix string
}

// loadConfig đọc cấu hình qua getenv (tên biến không kèm tiền tố). Thiếu biến bắt buộc của chế độ đang chọn thì lỗi: cầu không chạy nửa vời.
func loadConfig(getenv func(string) string) (config, error) {
	get := func(k, def string) string {
		if v := strings.TrimSpace(getenv(envPrefix + k)); v != "" {
			return v
		}
		return def
	}
	c := config{
		Addr: get("ADDR", "127.0.0.1:18190"), Key: get("KEY", ""), Mode: get("MODE", "llm"),
		LLMModel: get("LLM_MODEL", ""), LLMKey: get("LLM_API_KEY", ""), SystemPrompt: get("LLM_SYSTEM_PROMPT", defaultSystemPrompt),
		EAISToken: get("EAIS_TOKEN", ""), ConvPrefix: get("CONVERSATION_PREFIX", "chat"),
		CallbackHosts:  map[string]bool{},
		FallbackPrompt: get("FALLBACK_SYSTEM_PROMPT", defaultFallbackPrompt), FallbackLabel: get("FALLBACK_LABEL", defaultFallbackLabel),
		CallOnlyReply: get("CALL_ONLY_REPLY", defaultCallOnlyReply), ImageRefReply: get("IMAGE_REF_REPLY", defaultImageRefReply),
		ImagePrompt: get("IMAGE_SYSTEM_PROMPT", defaultImagePrompt), ImageLabel: get("IMAGE_LABEL", defaultImageLabel),
		ImageFailReply: get("IMAGE_FAIL_REPLY", defaultImageFailReply),
	}
	var errs []error
	need := func(k, v string) {
		if v == "" {
			errs = append(errs, fmt.Errorf("thiếu %s%s", envPrefix, k))
		}
	}
	num := func(k, def string, min int) int {
		n, err := strconv.Atoi(get(k, def))
		if err != nil || n < min {
			errs = append(errs, fmt.Errorf("%s%s phải là số nguyên ≥ %d", envPrefix, k, min))
		}
		return n
	}
	need("KEY", c.Key)
	c.MaxInflight = num("MAX_INFLIGHT", "8", 1)
	c.QueueSize = num("QUEUE_SIZE", "256", 1)
	for _, h := range strings.Split(get("CALLBACK_HOSTS", ""), ",") {
		if h = strings.TrimSpace(h); h == "" {
			continue
		}
		host, port, err := net.SplitHostPort(strings.ToLower(h))
		if p, perr := strconv.Atoi(port); err != nil || host == "" || perr != nil || p < 1 || p > 65535 {
			errs = append(errs, fmt.Errorf("%sCALLBACK_HOSTS: %q không phải host:port", envPrefix, h))
			continue
		}
		c.CallbackHosts[net.JoinHostPort(host, port)] = true
	}
	if len(c.CallbackHosts) == 0 {
		errs = append(errs, fmt.Errorf("thiếu %sCALLBACK_HOSTS (danh sách host:port, ngăn bằng dấu phẩy)", envPrefix))
	}
	// Mục sai là lỗi khởi động, không bỏ qua: bỏ qua thì phòng đó lặng lẽ đi model (EAIS_ROOMS) / lặng lẽ không đọc ảnh (IMAGE_ROOMS).
	rooms := func(k string) map[string]bool {
		m := map[string]bool{}
		for _, r := range strings.Split(get(k, ""), ",") {
			if r = strings.TrimSpace(r); r == "" {
				continue
			}
			if !digits(r) || r[0] == '0' { // khoá phải ở dạng chuẩn: answererFor bỏ số 0 đầu của id đến rồi mới tra, khoá "02" không bao giờ khớp
				errs = append(errs, fmt.Errorf("%s%s: %q không phải conversation_id (1–%d chữ số, không bắt đầu bằng 0)", envPrefix, k, r, maxIDDigits))
				continue
			}
			m[r] = true
		}
		return m
	}
	c.EAISRooms, c.ImageRooms = rooms("EAIS_ROOMS"), rooms("IMAGE_ROOMS")
	for _, h := range strings.Split(get("IMAGE_HOSTS", ""), ",") {
		if h = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(h)), "."); h == "" {
			continue
		}
		if !hostSuffix.MatchString(h) {
			errs = append(errs, fmt.Errorf("%sIMAGE_HOSTS: %q không phải hậu tố tên miền (vd. cdn.example.com, có ít nhất một dấu chấm)", envPrefix, h))
			continue
		}
		c.ImageHosts = append(c.ImageHosts, h)
	}
	c.ImageMaxBytes = num("IMAGE_MAX_BYTES", strconv.Itoa(20<<20), 1)
	c.ImageMaxInflight = num("IMAGE_MAX_INFLIGHT", "2", 1)
	if len(c.ImageRooms) > 0 && len(c.ImageHosts) == 0 {
		errs = append(errs, fmt.Errorf("%sIMAGE_ROOMS cần %sIMAGE_HOSTS (hậu tố host được tải ảnh)", envPrefix, envPrefix))
	}
	if len(c.ImageRooms) > 0 && c.Mode != "llm" { // đường ảnh hỏi model bằng LLM_* — chỉ MODE=llm có
		errs = append(errs, fmt.Errorf("%sIMAGE_ROOMS chỉ dùng với MODE=llm", envPrefix))
	}
	switch c.Mode {
	case "llm":
		c.LLMURL = endpoint(get("LLM_BASE_URL", ""), "/chat/completions", "LLM_BASE_URL", &errs)
		need("LLM_MODEL", c.LLMModel)
		c.MaxTokens = num("LLM_MAX_TOKENS", "0", 0)
		c.HistoryTurns = num("HISTORY_TURNS", "6", 0)
	case "eais": // URL / token EAIS đọc ngay dưới, chung với ca có EAIS_ROOMS
	default:
		errs = append(errs, fmt.Errorf("%sMODE phải là llm hoặc eais, gặp %q", envPrefix, c.Mode))
	}
	// MODE=eais đưa MỌI phòng vào EAIS bằng cùng token (cùng tenant) với các phòng EAIS: phòng ngoài danh sách sẽ đọc được kho của tenant đó.
	if c.Mode == "eais" && len(c.EAISRooms) > 0 {
		errs = append(errs, fmt.Errorf("%sEAIS_ROOMS chỉ dùng với MODE=llm (MODE=eais cho mọi phòng hỏi kho của cùng một tenant)", envPrefix))
	}
	// Cờ sai hay đặt mà không có phòng EAIS là lỗi khởi động: bỏ qua thì người chạy tưởng cầu lai đang bật.
	switch v := get("EAIS_FALLBACK_LLM", "0"); {
	case v == "1":
		c.EAISFallbackLLM = true
	case v != "0":
		errs = append(errs, fmt.Errorf("%sEAIS_FALLBACK_LLM phải là 0 hoặc 1, gặp %q", envPrefix, v))
	}
	if c.EAISFallbackLLM && len(c.EAISRooms) == 0 {
		errs = append(errs, fmt.Errorf("%sEAIS_FALLBACK_LLM=1 cần EAIS_ROOMS (và MODE=llm)", envPrefix))
	}
	if c.Mode == "eais" || len(c.EAISRooms) > 0 {
		c.EAISURL = endpoint(get("EAIS_URL", ""), "/v1/ask", "EAIS_URL", &errs)
		need("EAIS_TOKEN", c.EAISToken)
	}
	return c, errors.Join(errs...)
}

// endpoint ghép URL gốc (http/https, có host) với đường dẫn.
func endpoint(base, path, name string, errs *[]error) string {
	u, err := url.Parse(base)
	if base == "" || err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		*errs = append(*errs, fmt.Errorf("%s%s phải là URL http(s) có host", envPrefix, name))
		return ""
	}
	return strings.TrimRight(base, "/") + path
}

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "chatbridge: cấu hình sai:\n"+err.Error())
		os.Exit(2)
	}
	b := newBridge(cfg, log)
	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "chatbridge:", err)
		os.Exit(1)
	}
	fmt.Printf("đang nghe %s (chế độ %s, phòng đi EAIS: %v, dự phòng model: %v, phòng đọc ảnh: %v)\n", ln.Addr(), cfg.Mode,
		slices.Sorted(maps.Keys(cfg.EAISRooms)), cfg.EAISFallbackLLM, slices.Sorted(maps.Keys(cfg.ImageRooms)))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	dropped := serve(ctx, b, ln, log)
	log.Info("đã dừng", "câu trả lời bị bỏ lúc tắt", dropped)
}

// serve phục vụ tới khi ctx huỷ, rồi tắt theo thứ tự: Shutdown (ngừng nhận, CHỜ handler đang chạy xong) rồi mới drain (việc đã nhận chạy nốt
// trong shutdownGrace, còn dở thì huỷ và đếm). srv.Serve trả về NGAY khi Shutdown bắt đầu, nên phải chờ kênh shut: drain sớm hơn thì một
// handler còn đang đọc thân có thể đưa việc vào sau khi drain đã đếm xong, và việc đó mất khi tiến trình thoát.
func serve(ctx context.Context, b *bridge, ln net.Listener, log *slog.Logger) int64 {
	srv := &http.Server{Handler: b.handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	shut := make(chan struct{})
	go func() {
		<-ctx.Done()
		sctx, scancel := context.WithTimeout(context.Background(), shutdownHTTP)
		defer scancel()
		_ = srv.Shutdown(sctx)
		close(shut)
	}()
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		log.Error("server dừng", "lỗi", err.Error())
		cancel()
	}
	<-shut
	return b.drain(shutdownGrace)
}
