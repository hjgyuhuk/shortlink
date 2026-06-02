package main

// Base62 字符表与盐值混淆参数。
//
// 短码生成思路:
//  1. 自增 ID 加偏移,避免起始 ID 过小导致短码只有 1~2 个字符。
//  2. 乘法盐值混淆: mixed = (id + offset) * multiplier (mod 2^32)。
//     - multiplier 取 Knuth 黄金比例常数 0x9E3779B1,是奇数,与 2^32 互质,
//       因此映射在 uint32 上是双射,不会出现冲突。
//     - 让相邻 ID 编码出截然不同的短码,避免可预测、可遍历。
//  3. 将混淆后的 uint32 用 Base62 编码为短字符串。
const (
	base62Chars            = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	saltMultiplier uint32  = 0x9E3779B1
	idOffset       uint64  = 1_000
)

// EncodeID 将自增 ID 编码为短码。
func EncodeID(id uint64) string {
	mixed := uint32(id+idOffset) * saltMultiplier
	return base62Encode(uint64(mixed))
}

func base62Encode(n uint64) string {
	if n == 0 {
		return base62Chars[:1]
	}
	buf := make([]byte, 0, 11)
	for n > 0 {
		buf = append(buf, base62Chars[n%62])
		n /= 62
	}
	for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return string(buf)
}
