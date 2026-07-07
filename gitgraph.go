package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// gcommit は Mermaid gitGraph 生成に必要な最小限のコミット情報。
// go-git のオブジェクトから変換して渡す（ネットワーク非依存＝単体テスト可能）。
type gcommit struct {
	Hash    string
	Parents []string
	When    time.Time
	Subject string
}

// branchTip は選択されたブランチとその tip コミット。
// 配列の先頭が基準ブランチ（最優先レーン）。
type branchTip struct {
	Name string
	Hash string
}

// buildGitGraph はコミット列と選択ブランチから Mermaid gitGraph マークダウンを生成する。
//
// 任意の履歴を Mermaid で厳密再現するのは不可能なため、視覚的な近似を優先する:
//   - 各コミットの「レーン」は、到達可能な選択ブランチのうち最優先（先頭に近い）もの。
//   - 分岐点は「そのレーンで最初に現れたコミットの第 1 親のレーン」から張る。
//   - マージは第 2 親以降のレーンを merge する（生成済みレーンのみ）。
//
// from / to がゼロ値なら、その側の期間制限は無し。orientation は "LR"（横長）/
// "TB"（縦長）/ "BT"。maxCommits は表示コミット数の上限（超過分は古い方から捨てる）。
// 戻り値はマークダウン本文と、実際に描画したコミット数。
func buildGitGraph(commits []gcommit, tips []branchTip, from, to time.Time, orientation string, maxCommits int) (string, int) {
	n := len(tips)
	if n == 0 {
		return "", 0
	}

	byHash := make(map[string]gcommit, len(commits))
	for _, c := range commits {
		byHash[c.Hash] = c
	}

	// 到達可能性: 各 tip から親方向へ辿り、コミットごとに到達可能な tip のビットマスクを作る。
	reach := make(map[string]uint, len(commits))
	for i, t := range tips {
		seen := make(map[string]bool)
		stack := []string{t.Hash}
		for len(stack) > 0 {
			h := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if seen[h] {
				continue
			}
			seen[h] = true
			c, ok := byHash[h]
			if !ok {
				continue
			}
			reach[h] |= 1 << uint(i)
			for _, p := range c.Parents {
				if !seen[p] {
					stack = append(stack, p)
				}
			}
		}
	}

	// 各ブランチの「第 1 親チェーン」（tip から parents[0] を辿った幹）を求める。
	// 幹の共有コミット（分岐前）は基準ブランチが優先所有し、ブランチ固有のコミットは
	// そのブランチが所有する、という割り当てを実現するためのもの。
	chain := make([]map[string]bool, n)
	for i, t := range tips {
		m := map[string]bool{}
		h := t.Hash
		for {
			c, ok := byHash[h]
			if !ok || m[h] {
				break
			}
			m[h] = true
			if len(c.Parents) == 0 {
				break
			}
			h = c.Parents[0]
		}
		chain[i] = m
	}

	// lane(hash) を決める:
	//   1. いずれかの第 1 親チェーン上にあれば、最優先（最小インデックス）のブランチ。
	//      → 分岐前の幹は基準ブランチへ、各ブランチの幹はそのブランチへ。
	//   2. どのチェーンにも無い枝コミットは、到達可能な最も具体的（最大インデックス）な
	//      ブランチへ寄せて幹（基準）を汚さない。
	lane := func(h string) int {
		for i := 0; i < n; i++ {
			if chain[i][h] {
				return i
			}
		}
		m := reach[h]
		for i := n - 1; i >= 0; i-- {
			if m&(1<<uint(i)) != 0 {
				return i
			}
		}
		return 0
	}

	// 表示対象 = 到達可能かつ期間内のコミット。
	inWindow := func(when time.Time) bool {
		if !from.IsZero() && when.Before(from) {
			return false
		}
		if !to.IsZero() && when.After(to) {
			return false
		}
		return true
	}
	disp := make([]gcommit, 0, len(commits))
	for _, c := range commits {
		if reach[c.Hash] == 0 {
			continue
		}
		if !inWindow(c.When) {
			continue
		}
		disp = append(disp, c)
	}

	// まず時刻昇順（同時刻はハッシュ）にし、上限超過なら新しい方を残す。
	byTime := func(a, b gcommit) bool {
		if a.When.Equal(b.When) {
			return a.Hash < b.Hash
		}
		return a.When.Before(b.When)
	}
	sort.Slice(disp, func(a, b int) bool { return byTime(disp[a], disp[b]) })
	if maxCommits > 0 && len(disp) > maxCommits {
		disp = disp[len(disp)-maxCommits:]
	}

	// 親が必ず子より先に来るようトポロジカルソートする（Kahn 法）。
	// 単純な時刻ソートだけだと、同一秒に作られたコミットで子が親より先に並び、
	// branch/checkout/merge の発行順が壊れる（checkout が branch より前に出る等）。
	// 同時に選べる候補の中では時刻→ハッシュが早いものを先に出し、履歴の見た目を保つ。
	dispSet := make(map[string]bool, len(disp))
	byDisp := make(map[string]gcommit, len(disp))
	for _, c := range disp {
		dispSet[c.Hash] = true
		byDisp[c.Hash] = c
	}
	indeg := make(map[string]int, len(disp))
	children := make(map[string][]string, len(disp))
	for _, c := range disp {
		for _, p := range c.Parents {
			if dispSet[p] {
				indeg[c.Hash]++
				children[p] = append(children[p], c.Hash)
			}
		}
	}
	ready := make([]string, 0, len(disp))
	for _, c := range disp {
		if indeg[c.Hash] == 0 {
			ready = append(ready, c.Hash)
		}
	}
	ordered := make([]gcommit, 0, len(disp))
	for len(ready) > 0 {
		best := 0
		for i := 1; i < len(ready); i++ {
			if byTime(byDisp[ready[i]], byDisp[ready[best]]) {
				best = i
			}
		}
		h := ready[best]
		ready = append(ready[:best], ready[best+1:]...)
		ordered = append(ordered, byDisp[h])
		for _, ch := range children[h] {
			indeg[ch]--
			if indeg[ch] == 0 {
				ready = append(ready, ch)
			}
		}
	}
	// 取りこぼし（想定外のサイクル等）は時刻順で末尾に補完する。
	if len(ordered) < len(disp) {
		seen := make(map[string]bool, len(ordered))
		for _, c := range ordered {
			seen[c.Hash] = true
		}
		for _, c := range disp {
			if !seen[c.Hash] {
				ordered = append(ordered, c)
			}
		}
	}
	disp = ordered

	inDisp := dispSet

	laneName := func(i int) string { return tips[i].Name }

	dir := "LR"
	switch orientation {
	case "TB", "BT", "LR":
		dir = orientation
	}

	var sb strings.Builder
	base := tips[0].Name
	// frontmatter で基準ブランチ名を指定（main 以外でも先頭レーンにできる）。
	sb.WriteString("---\n")
	sb.WriteString("config:\n")
	sb.WriteString("  gitGraph:\n")
	sb.WriteString(fmt.Sprintf("    mainBranchName: %q\n", base))
	sb.WriteString("---\n")
	sb.WriteString("gitGraph " + dir + ":\n")

	created := map[int]bool{0: true} // 基準レーンは最初から存在
	current := 0

	// firstParentLane は第 1 親（表示対象のときのみ）のレーンを返す。
	firstParentLane := func(c gcommit) (int, bool) {
		if len(c.Parents) == 0 {
			return 0, false
		}
		p := c.Parents[0]
		if inDisp[p] {
			return lane(p), true
		}
		return 0, false
	}

	for _, c := range disp {
		l := lane(c.Hash)

		if !created[l] {
			// 未生成レーン: 第 1 親のレーンへ checkout してから branch する。
			pl := 0
			if plane, ok := firstParentLane(c); ok {
				pl = plane
			}
			if current != pl {
				sb.WriteString("  checkout " + laneName(pl) + "\n")
				current = pl
			}
			sb.WriteString("  branch " + laneName(l) + "\n")
			created[l] = true
			current = l
		} else if current != l {
			sb.WriteString("  checkout " + laneName(l) + "\n")
			current = l
		}

		// マージ判定: 第 2 親以降で、生成済みかつ現在と異なるレーンがあれば merge。
		merged := false
		if len(c.Parents) >= 2 {
			for _, p := range c.Parents[1:] {
				if !inDisp[p] {
					continue
				}
				ol := lane(p)
				if ol != current && created[ol] {
					sb.WriteString(fmt.Sprintf("  merge %s id: %q\n", laneName(ol), commitLabel(c.Hash, c.Subject)))
					merged = true
					break
				}
			}
		}
		if !merged {
			sb.WriteString(fmt.Sprintf("  commit id: %q\n", commitLabel(c.Hash, c.Subject)))
		}
	}

	return sb.String(), len(disp)
}

// shortHash は先頭 7 文字の短縮ハッシュを返す。
func shortHash(h string) string {
	if len(h) > 7 {
		return h[:7]
	}
	return h
}

// commitLabel はノードに表示するラベル「<短縮ハッシュ>: <件名>」を返す。
// 件名が空ならハッシュのみ。Mermaid 構文を壊さないようサニタイズ・短縮する。
func commitLabel(hash, subject string) string {
	label := shortHash(hash)
	if s := sanitizeLabel(subject); s != "" {
		label += ": " + s
	}
	return label
}

// sanitizeLabel は Mermaid のラベルに使えるよう、引用符・改行を除去し、
// 長すぎる件名を短縮する。
func sanitizeLabel(s string) string {
	s = strings.ReplaceAll(s, "\"", "'")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.TrimSpace(s)
	const maxRunes = 40
	if r := []rune(s); len(r) > maxRunes {
		s = string(r[:maxRunes-1]) + "…"
	}
	return s
}

// firstLine はメッセージの先頭行（件名）を返す。
func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}
