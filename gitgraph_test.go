package main

import (
	"strings"
	"testing"
	"time"
)

// tt はテスト用の時刻生成ヘルパ（day 日目）。
func tt(day int) time.Time {
	return time.Date(2026, 1, day, 0, 0, 0, 0, time.UTC)
}

// 直線的な履歴が main レーンに commit として並ぶこと。
func TestBuildGitGraph_Linear(t *testing.T) {
	commits := []gcommit{
		{Hash: "aaaaaaa0", When: tt(1)},
		{Hash: "bbbbbbb0", Parents: []string{"aaaaaaa0"}, When: tt(2)},
		{Hash: "ccccccc0", Parents: []string{"bbbbbbb0"}, When: tt(3)},
	}
	tips := []branchTip{{Name: "main", Hash: "ccccccc0"}}

	md, count := buildGitGraph(commits, tips, time.Time{}, time.Time{}, "LR", 300)
	if count != 3 {
		t.Fatalf("count = %d, want 3", count)
	}
	if !strings.Contains(md, "mainBranchName: \"main\"") {
		t.Errorf("frontmatter に mainBranchName が無い:\n%s", md)
	}
	if !strings.Contains(md, "gitGraph LR:") {
		t.Errorf("向き LR が無い:\n%s", md)
	}
	if strings.Count(md, "commit id:") != 3 {
		t.Errorf("commit が 3 個でない:\n%s", md)
	}
	if strings.Contains(md, "branch ") {
		t.Errorf("直線履歴で branch が発行された:\n%s", md)
	}
}

// 分岐 + マージがある履歴で branch / checkout / merge が発行されること。
func TestBuildGitGraph_BranchAndMerge(t *testing.T) {
	// main: c0 -> c1 ------------> m(merge)
	//                \-> f1 -> f2 /
	commits := []gcommit{
		{Hash: "c0", When: tt(1)},
		{Hash: "c1", Parents: []string{"c0"}, When: tt(2)},
		{Hash: "f1", Parents: []string{"c1"}, When: tt(3)},
		{Hash: "f2", Parents: []string{"f1"}, When: tt(4)},
		{Hash: "m0", Parents: []string{"c1", "f2"}, When: tt(5)},
	}
	tips := []branchTip{
		{Name: "main", Hash: "m0"},
		{Name: "feature", Hash: "f2"},
	}

	md, count := buildGitGraph(commits, tips, time.Time{}, time.Time{}, "LR", 300)
	if count != 5 {
		t.Fatalf("count = %d, want 5", count)
	}
	if !strings.Contains(md, "branch feature") {
		t.Errorf("branch feature が無い:\n%s", md)
	}
	if !strings.Contains(md, "merge feature") {
		t.Errorf("merge feature が無い:\n%s", md)
	}
	if !strings.Contains(md, "checkout") {
		t.Errorf("checkout が無い:\n%s", md)
	}
}

// 期間フィルタで範囲外のコミットが除外されること。
func TestBuildGitGraph_PeriodFilter(t *testing.T) {
	commits := []gcommit{
		{Hash: "a0", When: tt(1)},
		{Hash: "b0", Parents: []string{"a0"}, When: tt(5)},
		{Hash: "c0", Parents: []string{"b0"}, When: tt(10)},
	}
	tips := []branchTip{{Name: "main", Hash: "c0"}}

	// 3〜7 日のみ → b0 のみ表示。
	from := tt(3)
	to := tt(7)
	_, count := buildGitGraph(commits, tips, from, to, "TB", 300)
	if count != 1 {
		t.Fatalf("期間フィルタ後の count = %d, want 1", count)
	}
}

// 縦長指定で gitGraph TB: が出ること。
func TestBuildGitGraph_Orientation(t *testing.T) {
	commits := []gcommit{{Hash: "a0", When: tt(1)}}
	tips := []branchTip{{Name: "main", Hash: "a0"}}
	md, _ := buildGitGraph(commits, tips, time.Time{}, time.Time{}, "TB", 300)
	if !strings.Contains(md, "gitGraph TB:") {
		t.Errorf("向き TB が無い:\n%s", md)
	}
}

// maxCommits 超過時は新しい方が残ること。
func TestBuildGitGraph_MaxCommits(t *testing.T) {
	commits := []gcommit{
		{Hash: "a0", When: tt(1)},
		{Hash: "b0", Parents: []string{"a0"}, When: tt(2)},
		{Hash: "c0", Parents: []string{"b0"}, When: tt(3)},
	}
	tips := []branchTip{{Name: "main", Hash: "c0"}}
	md, count := buildGitGraph(commits, tips, time.Time{}, time.Time{}, "LR", 2)
	if count != 2 {
		t.Fatalf("count = %d, want 2", count)
	}
	if strings.Contains(md, "\"a0\"") {
		t.Errorf("最古コミット a0 が残っている（新しい方を残すべき）:\n%s", md)
	}
}
