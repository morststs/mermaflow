package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// go-git を用いた実クローン → ブランチ一覧 → gitGraph 生成の統合テスト。
// git CLI と一時リポジトリ作成が必要なため、既定ではスキップし、
// MERMAFLOW_IT=1 のときのみ実行する。
func TestGitServiceIntegration(t *testing.T) {
	if os.Getenv("MERMAFLOW_IT") == "" {
		t.Skip("統合テストは MERMAFLOW_IT=1 のときのみ実行")
	}

	repo := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	commit := func(msg string) {
		run("commit", "--allow-empty", "-m", msg)
	}

	// 昔のリポジトリ想定でデフォルトブランチは master（main ではない）。
	run("init", "-b", "master")
	commit("c0")
	commit("c1")
	run("checkout", "-b", "feature")
	commit("f1")
	commit("f2")
	run("checkout", "master")
	run("merge", "--no-ff", "-m", "merge feature", "feature")

	g := NewGitService(t.TempDir())
	req := RepoRequest{URL: repo, AuthType: "none"}

	branches, err := g.ListBranches(req)
	if err != nil {
		t.Fatalf("ListBranches: %v", err)
	}
	names := map[string]bool{}
	for _, b := range branches {
		names[b.Name] = true
	}
	if !names["master"] || !names["feature"] {
		t.Fatalf("期待したブランチが無い: %+v", branches)
	}
	// デフォルトブランチ master が既定判定されていること。
	for _, b := range branches {
		if b.Name == "master" && !b.IsDefault {
			t.Errorf("master が既定ブランチと判定されていない: %+v", b)
		}
	}

	res, err := g.GenerateGraph(GraphRequest{
		Repo:        req,
		Branches:    []string{"master", "feature"},
		AllPeriod:   true,
		Orientation: "LR",
	})
	if err != nil {
		t.Fatalf("GenerateGraph: %v", err)
	}
	if !strings.Contains(res.Markdown, "```mermaid") {
		t.Errorf("mermaid フェンスが無い:\n%s", res.Markdown)
	}
	// 基準ブランチ名が master になっていること（main 決め打ちでない）。
	if !strings.Contains(res.Markdown, `mainBranchName: "master"`) {
		t.Errorf("mainBranchName が master でない:\n%s", res.Markdown)
	}
	if !strings.Contains(res.Markdown, "branch feature") {
		t.Errorf("branch feature が無い:\n%s", res.Markdown)
	}
	if !strings.Contains(res.Markdown, "merge feature") {
		t.Errorf("merge feature が無い:\n%s", res.Markdown)
	}
	// コミットのラベルに件名（コメント）が含まれること。
	if !strings.Contains(res.Markdown, ": f2") {
		t.Errorf("コミットラベルに件名が含まれていない:\n%s", res.Markdown)
	}
	if res.CommitCount != 5 {
		t.Errorf("CommitCount = %d, want 5", res.CommitCount)
	}

	// キャッシュ再利用パス（fetch 経路）も一度通す。
	if _, err := g.ListBranches(req); err != nil {
		t.Fatalf("2 回目 ListBranches（キャッシュ）: %v", err)
	}
}
