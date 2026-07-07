package main

import (
	"strings"
	"testing"
	"time"
)

// 同一秒に作られたコミット（子と親のタイムスタンプが等しい）でも、トポロジカルソートに
// より親が子より先に発行され、Mermaid 構文が壊れないことの回帰テスト。
// 具体的には `checkout` が `branch` より前に出ない／マージが commit に化けないこと。
func TestBuildGitGraph_EqualTimestampsTopoOrder(t *testing.T) {
	ts := time.Date(2026, 7, 7, 0, 54, 23, 0, time.UTC)
	tsOld := time.Date(2026, 7, 7, 0, 54, 22, 0, time.UTC)
	// c0 <- c1 <- f1 <- f2、m0 = merge(c1, f2)。f1/f2/m0 は同一秒。
	commits := []gcommit{
		{Hash: "58eed0c", When: tsOld},
		{Hash: "a82734a", Parents: []string{"58eed0c"}, When: tsOld},
		{Hash: "f75f7cb", Parents: []string{"a82734a"}, When: ts},
		{Hash: "d21a350", Parents: []string{"f75f7cb"}, When: ts},
		{Hash: "f836e48", Parents: []string{"a82734a", "d21a350"}, When: ts},
	}
	tips := []branchTip{{Name: "main", Hash: "f836e48"}, {Name: "feature", Hash: "d21a350"}}

	md, count := buildGitGraph(commits, tips, time.Time{}, time.Time{}, "LR", 300)
	if count != 5 {
		t.Fatalf("count = %d, want 5", count)
	}
	if !strings.Contains(md, "merge feature") {
		t.Errorf("マージが merge として発行されていない:\n%s", md)
	}
	// branch は checkout より前に現れなければならない。
	bi := strings.Index(md, "branch feature")
	ci := strings.Index(md, "checkout feature")
	if bi < 0 {
		t.Fatalf("branch feature が無い:\n%s", md)
	}
	if ci >= 0 && ci < bi {
		t.Errorf("checkout feature が branch feature より前に出ている（不正な Mermaid）:\n%s", md)
	}
}
