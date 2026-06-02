package main

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/BurntSushi/toml"
)

// PassthroughRule 定义一个原域名集合 → 短前缀 的映射。
//
// 例如:
//
//	[[passthrough]]
//	prefix  = "yt"
//	domains = ["youtu.be", "youtube.com"]
//
// 命中后,https://youtu.be/OOtYT1sAN78?t=1 会变成 {host}/yt/OOtYT1sAN78?t=1;
// 反向解析时使用 domains 列表的第一个(规范域名)还原。
type PassthroughRule struct {
	Prefix  string   `toml:"prefix"`
	Domains []string `toml:"domains"`
}

type passthroughConfig struct {
	Passthrough []PassthroughRule `toml:"passthrough"`
}

// Passthrough 提供"形态保持型"短链:命中配置的 URL 被改写为相对前缀形式,
// 反向解析是同一函数的逆运算,服务端无状态,无需持久化。
type Passthrough struct {
	byDomain  map[string]string   // domain (lowercase) -> prefix
	byPrefix  map[string]string   // prefix -> 规范 domain
	prefixSet map[string]struct{} // 快速判定首段是否为 prefix
}

func emptyPassthrough() *Passthrough {
	return &Passthrough{
		byDomain:  map[string]string{},
		byPrefix:  map[string]string{},
		prefixSet: map[string]struct{}{},
	}
}

// LoadPassthrough 从 TOML 加载映射;path 为空时返回空映射(功能关闭)。
func LoadPassthrough(path string) (*Passthrough, error) {
	if path == "" {
		return emptyPassthrough(), nil
	}
	var cfg passthroughConfig
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	return buildPassthrough(cfg.Passthrough)
}

func buildPassthrough(rules []PassthroughRule) (*Passthrough, error) {
	p := emptyPassthrough()
	for i, r := range rules {
		prefix := strings.TrimSpace(r.Prefix)
		if prefix == "" {
			return nil, fmt.Errorf("passthrough rule #%d: prefix is required", i+1)
		}
		if strings.ContainsAny(prefix, "/.#?") {
			return nil, fmt.Errorf("passthrough rule #%d: prefix %q must not contain '/', '.', '#' or '?'", i+1, prefix)
		}
		if _, dup := p.byPrefix[prefix]; dup {
			return nil, fmt.Errorf("passthrough rule #%d: duplicate prefix %q", i+1, prefix)
		}
		if prefix == "assets" || prefix == "api" {
			return nil, fmt.Errorf("passthrough rule #%d: prefix %q is reserved", i+1, prefix)
		}
		if len(r.Domains) == 0 {
			return nil, fmt.Errorf("passthrough rule #%d (%q): domains is empty", i+1, prefix)
		}

		canonical := ""
		for _, d := range r.Domains {
			d = strings.ToLower(strings.TrimSpace(d))
			if d == "" {
				continue
			}
			if _, dup := p.byDomain[d]; dup {
				return nil, fmt.Errorf("passthrough rule #%d (%q): domain %q already mapped to another prefix", i+1, prefix, d)
			}
			p.byDomain[d] = prefix
			if canonical == "" {
				canonical = d
			}
		}
		if canonical == "" {
			return nil, fmt.Errorf("passthrough rule #%d (%q): no usable domain", i+1, prefix)
		}
		p.byPrefix[prefix] = canonical
		p.prefixSet[prefix] = struct{}{}
	}
	return p, nil
}

// Shorten 把命中的 URL 改写为相对短形式(如 "/yt/OOtYT1sAN78?t=1")。
// 未命中返回 ("", false);u 不能为 nil。
func (p *Passthrough) Shorten(u *url.URL) (string, bool) {
	if p == nil || u == nil {
		return "", false
	}
	host := strings.ToLower(u.Hostname())
	prefix, ok := p.byDomain[host]
	if !ok {
		return "", false
	}
	rel := "/" + prefix + u.EscapedPath()
	if u.RawQuery != "" {
		rel += "?" + u.RawQuery
	}
	if u.Fragment != "" {
		rel += "#" + u.EscapedFragment()
	}
	return rel, true
}

// LookupPrefix 判定路径首段是否为已注册的 passthrough prefix。
func (p *Passthrough) LookupPrefix(first string) (canonical string, ok bool) {
	if p == nil {
		return "", false
	}
	canonical, ok = p.byPrefix[first]
	return
}

// RuleCount 返回已加载的规则数(prefix 数 + domain 数)。
func (p *Passthrough) RuleCount() (prefixes, domains int) {
	if p == nil {
		return 0, 0
	}
	return len(p.byPrefix), len(p.byDomain)
}

// Resolve 把"prefix/rest"还原为完整 URL(rest 已剥离开头 /)。
func (p *Passthrough) Resolve(prefix, rest, rawQuery, fragment string) (string, bool) {
	canonical, ok := p.LookupPrefix(prefix)
	if !ok {
		return "", false
	}
	target := "https://" + canonical
	if rest != "" {
		target += "/" + rest
	}
	if rawQuery != "" {
		target += "?" + rawQuery
	}
	if fragment != "" {
		target += "#" + fragment
	}
	return target, true
}

// ErrPassthroughConfig 包装配置解析错误。
var ErrPassthroughConfig = errors.New("passthrough config")
