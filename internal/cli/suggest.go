package cli

import "strings"

// 仅对未知参数名给出唯一且接近的建议，不猜测参数值，不自动重试。
func suggestFlag(name string) string {
	if len(name) < 3 || len(name) > 64 {
		return ""
	}
	name = strings.ToLower(name)
	limit := 1
	if len(name) >= 6 {
		limit = 2
	}
	best, suggestion := limit+1, ""
	consider := func(candidate, prefix string) {
		if len(candidate) < 3 || len(candidate) > len(name)+limit || len(name) > len(candidate)+limit {
			return
		}
		d := editDistance(name, candidate)
		if d < best {
			best, suggestion = d, prefix+candidate
		} else if d == best {
			suggestion = ""
		}
	}
	for _, group := range sections {
		for _, item := range group.flags {
			consider(item.long, "--")
			if item.name != item.long {
				consider(item.name, "-")
			}
		}
	}
	return suggestion
}

// 参数名均为 ASCII。只保留上一行，计算插入、删除和替换所需的最少次数。
func editDistance(a, b string) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := 0; i < len(a); i++ {
		diagonal := row[0]
		row[0]++
		for j := 1; j <= len(b); j++ {
			cost := diagonal
			if a[i] != b[j-1] {
				cost++
			}
			if row[j]+1 < cost {
				cost = row[j] + 1
			}
			if row[j-1]+1 < cost {
				cost = row[j-1] + 1
			}
			diagonal, row[j] = row[j], cost
		}
	}
	return row[len(b)]
}
