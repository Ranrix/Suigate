package cache

import (
	"strings"
	"time"
)

const captchaPrefix = "captcha:"
const captchaTTL = 5 * time.Minute

type CaptchaStore struct{}

func (s *CaptchaStore) Set(id string, value string) error {
	Set(captchaPrefix+id, value, captchaTTL)
	return nil
}

func (s *CaptchaStore) Get(id string, clear bool) string {
	if clear {
		val, ok := Take(captchaPrefix + id)
		if !ok {
			return ""
		}
		return val
	}
	val, ok := Get(captchaPrefix + id)
	if !ok {
		return ""
	}
	return val
}

func (s *CaptchaStore) Verify(id, answer string, clear bool) bool {
	v := s.Get(id, clear)
	return v != "" && strings.EqualFold(v, answer)
}
