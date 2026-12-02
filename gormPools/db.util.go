package gormPools

import (
	_fmt "fmt"
	_strings "strings"
)

func EscapeLike(s string) string {
	s = _strings.ReplaceAll(s, `\`, `\\`)
	s = _strings.ReplaceAll(s, "%", `\%`)
	return _strings.ReplaceAll(s, "_", `\_`)
}

// LikeContains 组装「包含」匹配 pattern：%关键字%，关键字部分按字面量转义。
func LikeContains(keyword string) string { return _fmt.Sprintf("%%%s%%", EscapeLike(keyword)) }

// LikeStartsWith 组装「前缀」匹配 pattern：关键字%，关键字部分按字面量转义。
func LikeStartsWith(keyword string) string { return _fmt.Sprintf("%s%%", EscapeLike(keyword)) }

// LikeEndsWith 组装「后缀」匹配 pattern：%关键字，关键字部分按字面量转义。
func LikeEndsWith(keyword string) string { return _fmt.Sprintf("%%%s", EscapeLike(keyword)) }
