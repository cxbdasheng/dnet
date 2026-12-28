package helper

import (
	"strings"

	"golang.org/x/net/publicsuffix"
)

// RootDomain 按 ICANN 公共后缀推断父域，避免把托管平台的私有后缀当作 DNS 分区边界。
func RootDomain(domain string) string {
	domain = strings.TrimPrefix(domain, "*.")
	suffix, icann := publicsuffix.PublicSuffix(domain)
	for !icann {
		// 私有后缀可能有多层。未知顶级域名沿用最后两段的规则。
		_, parent, ok := strings.Cut(suffix, ".")
		if !ok {
			break
		}
		suffix, icann = publicsuffix.PublicSuffix(parent)
	}

	prefix, ok := strings.CutSuffix(domain, "."+suffix)
	if !ok {
		return domain
	}
	return domain[strings.LastIndexByte(prefix, '.')+1:]
}
