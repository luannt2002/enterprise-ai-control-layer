package reports

import (
	"fmt"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type dupHit struct {
	reason Reason
	ref    string
}

func (c *opctx) hasContent(key, hash string) (bool, error) {
	vs, err := c.versionsOf(key)
	if err != nil {
		return false, err
	}
	for _, v := range vs {
		if v.ContentHash == hash {
			return true, nil
		}
	}
	return false, nil
}

func (c *opctx) tr12(it *Item, hash, fp string) (*dupHit, error) {
	base, err := c.get(it.Key)
	if err != nil {
		return nil, err
	}
	if base != nil {
		same, err := c.hasContent(base.Key, hash)
		if err != nil {
			return nil, err
		}
		if same {
			return &dupHit{reason: ReasonDuplicateKey, ref: base.Key}, nil
		}
		return c.idConflict(it, base.Key, hash)
	}
	other, err := c.tx.findByFingerprint(fp)
	if err != nil {
		return nil, err
	}
	if other != "" {
		return &dupHit{reason: ReasonDuplicateFingerprint, ref: other}, nil
	}
	return nil, nil
}

func (c *opctx) idConflict(it *Item, baseKey, hash string) (*dupHit, error) {
	for n := 8; n <= len(hash); n *= 2 {
		cand := it.Key + "~" + hash[:n]
		r, err := c.get(cand)
		if err != nil {
			return nil, err
		}
		if r == nil {
			it.Key = cand
			it.Verdict = Verdict{
				Outcome: OutcomeHeld, Reason: ReasonIDConflict,
				Detail: fmt.Sprintf("cùng mã nguồn %s nhưng khác nội dung với mọi phiên bản (§2.4); bản này mang khoá có hậu tố băm %s", baseKey, hash[:n]),
			}
			return nil, nil
		}
		same, err := c.hasContent(cand, hash)
		if err != nil {
			return nil, err
		}
		if same {
			return &dupHit{reason: ReasonDuplicateKey, ref: cand}, nil
		}
	}
	return nil, contracts.Label(contracts.FaultData, fmt.Errorf("không cấp được khoá có hậu tố băm cho %q: mọi độ dài đã bị chiếm", it.Key))
}
