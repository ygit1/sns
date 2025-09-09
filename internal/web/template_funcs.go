package web

import (
	"fmt"
	"html/template"
	"regexp"
	"strings"
	"time"
)

func GetTemplateFuncs() template.FuncMap {
	return template.FuncMap{
		"substr": func(s string, start int, length int) string {
			if start >= len(s) {
				return ""
			}
			end := start + length
			if end > len(s) {
				end = len(s)
			}
			return s[start:end]
		},
		"upper": func(s string) string {
			return strings.ToUpper(s)
		},
		"timeAgo": func(t time.Time) string {
			diff := time.Since(t)
			
			if diff < time.Minute {
				return "たった今"
			}
			if diff < time.Hour {
				return fmt.Sprintf("%d分前", int(diff.Minutes()))
			}
			if diff < 24*time.Hour {
				return fmt.Sprintf("%d時間前", int(diff.Hours()))
			}
			if diff < 7*24*time.Hour {
				return fmt.Sprintf("%d日前", int(diff.Hours()/24))
			}
			
			return t.Format("2006/01/02")
		},
		"formatContent": func(content string) template.HTML {
			// ハッシュタグをリンクに変換
			hashtagRe := regexp.MustCompile(`#(\w+)`)
			content = hashtagRe.ReplaceAllString(content, `<a href="/hashtag/$1" style="color: #1da1f2; font-weight: 600; text-decoration: none;">#$1</a>`)
			
			// メンションをリンクに変換
			mentionRe := regexp.MustCompile(`@(\w+)`)
			content = mentionRe.ReplaceAllString(content, `<a href="/profile/$1" style="color: #1da1f2; font-weight: 600; text-decoration: none;">@$1</a>`)
			
			// 改行をHTMLの改行に変換
			content = strings.ReplaceAll(content, "\n", "<br>")
			
			return template.HTML(content)
		},
	}
}