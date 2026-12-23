package dork

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"strings"
)

// Task pairs a generated dork query with its target domain.
type Task struct {
	Domain string
	Query  string
}

// ReadAndDeduplicate loads non-empty, non-comment lines from a file and filters duplicates.
func ReadAndDeduplicate(filename string) ([]string, int, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, 0, err
	}
	defer file.Close()

	seen := make(map[string]struct{})
	var uniqueLines []string
	totalRaw := 0

	scanner := bufio.NewScanner(file)
	firstLine := true

	for scanner.Scan() {
		totalRaw++
		line := scanner.Text()

		if firstLine {
			line = strings.TrimPrefix(line, "\ufeff") // Strip UTF-8 BOM
			firstLine = false
		}

		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if _, exists := seen[line]; !exists {
			seen[line] = struct{}{}
			uniqueLines = append(uniqueLines, line)
		}
	}

	return uniqueLines, totalRaw - len(uniqueLines), scanner.Err()
}

// SanitizeDomain strips URL scheme and trailing slashes from a target domain.
func SanitizeDomain(rawURL string) string {
	s := strings.TrimSpace(rawURL)
	if idx := strings.Index(s, "://"); idx != -1 {
		s = s[idx+3:]
	}
	return strings.TrimRight(s, "/")
}

// SanitizePath trims whitespace and leading/trailing slashes from a path.
func SanitizePath(rawPath string) string {
	return strings.Trim(strings.TrimSpace(rawPath), "/")
}

// Build synthesizes input URLs and paths into dork tasks and writes them to outPath.
func Build(urls, paths []string, outPath string) ([]Task, error) {
	outFile, err := os.Create(outPath)
	if err != nil {
		return nil, err
	}
	defer outFile.Close()

	writer := bufio.NewWriterSize(outFile, 1024*1024)
	defer writer.Flush()

	var dorks []Task
	for _, rawURL := range urls {
		cleanDomain := SanitizeDomain(rawURL)
		if cleanDomain == "" {
			continue
		}

		for _, rawPath := range paths {
			cleanPath := SanitizePath(rawPath)
			if cleanPath == "" {
				continue
			}

			var dork string
			if strings.ContainsAny(cleanPath, "/ :?=&") {
				dork = fmt.Sprintf("site:%s inurl:\"%s\"", cleanDomain, cleanPath)
			} else {
				dork = fmt.Sprintf("site:%s inurl:%s", cleanDomain, cleanPath)
			}

			dorks = append(dorks, Task{Domain: cleanDomain, Query: dork})
			_, _ = writer.WriteString(dork + "\n")
		}
	}

	return dorks, nil
}

// MatchesDomain checks whether rawLink belongs to targetDomain (or its subdomains).
func MatchesDomain(rawLink, targetDomain string) bool {
	parsed, err := url.Parse(rawLink)
	if err != nil {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	target := strings.TrimPrefix(strings.ToLower(targetDomain), "www.")
	return host == target || strings.HasSuffix(host, "."+target)
}

// ExtractTargetURL unwraps Google redirect links (/url?q=... or /url?url=...) to the direct destination URL.
func ExtractTargetURL(rawLink string) string {
	if rawLink == "" {
		return ""
	}
	parsed, err := url.Parse(rawLink)
	if err != nil {
		return rawLink
	}
	host := strings.ToLower(parsed.Hostname())
	if strings.HasSuffix(host, "google.com") || strings.Contains(host, ".google.") {
		if parsed.Path == "/url" {
			q := parsed.Query().Get("q")
			if q == "" {
				q = parsed.Query().Get("url")
			}
			if q != "" {
				return q
			}
		}
		return ""
	}
	return rawLink
}

// FilterLinks retains only links matching the task's target domain and inurl path keyword.
func FilterLinks(links []string, task Task) []string {
	domainLower := strings.ToLower(strings.TrimSpace(task.Domain))
	pathKeyword := ""
	if idx := strings.Index(strings.ToLower(task.Query), "inurl:"); idx != -1 {
		rest := task.Query[idx+len("inurl:"):]
		if sp := strings.IndexAny(rest, " \t"); sp != -1 {
			rest = rest[:sp]
		}
		pathKeyword = strings.ToLower(strings.Trim(rest, `"'`))
	}

	var filtered []string
	for _, l := range links {
		u, perr := url.Parse(l)
		if perr != nil {
			continue
		}
		if domainLower != "" {
			host := strings.ToLower(u.Hostname())
			if host != domainLower && !strings.HasSuffix(host, "."+domainLower) {
				continue
			}
		}
		if pathKeyword != "" {
			urlPath := strings.ToLower(u.Path + u.RawQuery)
			if !strings.Contains(urlPath, pathKeyword) {
				continue
			}
		}
		filtered = append(filtered, l)
	}
	return filtered
}

// ShortLabel formats a compact target/path label (e.g. "github.com/privacy") for display.
func ShortLabel(task Task) string {
	if task.Domain != "" {
		if idx := strings.Index(strings.ToLower(task.Query), "inurl:"); idx != -1 {
			kw := strings.TrimSpace(task.Query[idx+len("inurl:"):])
			return task.Domain + "/" + strings.TrimLeft(kw, "/")
		}
	}
	return task.Query
}
