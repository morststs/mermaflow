package main

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/transport"
	githttp "github.com/go-git/go-git/v5/plumbing/transport/http"
	gitssh "github.com/go-git/go-git/v5/plumbing/transport/ssh"
	"golang.org/x/crypto/ssh"
)

// RepoRequest はリポジトリの場所と認証情報。
type RepoRequest struct {
	URL string `json:"url"`
	// authType: "sshKey" | "sshPassword" | "sshAgent" | "http" | "none"
	AuthType   string `json:"authType"`
	Username   string `json:"username"`   // HTTP Basic のユーザー名
	Password   string `json:"password"`   // HTTP パスワード/トークン, または SSH パスワード
	KeyPath    string `json:"keyPath"`    // SSH 秘密鍵ファイルパス
	KeyData    string `json:"keyData"`    // SSH 秘密鍵の内容（ペースト）
	Passphrase string `json:"passphrase"` // SSH 鍵のパスフレーズ
	Insecure   bool   `json:"insecure"`   // SSH ホスト鍵チェックをスキップ
}

// BranchInfo はブランチ一覧の 1 要素。
type BranchInfo struct {
	Name       string `json:"name"`
	Hash       string `json:"hash"`
	IsDefault  bool   `json:"isDefault"`
	LastCommit string `json:"lastCommit"` // RFC3339
	Subject    string `json:"subject"`
}

// GraphRequest は gitGraph 生成条件。
type GraphRequest struct {
	Repo        RepoRequest `json:"repo"`
	Branches    []string    `json:"branches"`    // 選択ブランチ（先頭が基準）
	AllPeriod   bool        `json:"allPeriod"`   // true なら全期間
	From        string      `json:"from"`        // "YYYY-MM-DD"（省略可）
	To          string      `json:"to"`          // "YYYY-MM-DD"（省略可）
	Orientation string      `json:"orientation"` // "LR" | "TB"
	MaxCommits  int         `json:"maxCommits"`  // 表示上限（0 で既定 300）
}

// GraphResult は生成結果。
type GraphResult struct {
	Markdown    string `json:"markdown"`
	CommitCount int    `json:"commitCount"`
}

// GitService はリポジトリのクローン/フェッチと gitGraph 生成を担う。
type GitService struct {
	cacheDir string
}

func NewGitService(cacheDir string) *GitService {
	return &GitService{cacheDir: cacheDir}
}

// ListBranches はリポジトリをクローン/フェッチしてブランチ一覧を返す。
// 既定ブランチを先頭に、以降は最終コミット日時の降順で並べる。
func (g *GitService) ListBranches(req RepoRequest) ([]BranchInfo, error) {
	repo, err := g.ensureRepo(req)
	if err != nil {
		return nil, err
	}

	defName := ""
	if head, err := repo.Reference(plumbing.HEAD, false); err == nil && head.Type() == plumbing.SymbolicReference {
		defName = head.Target().Short()
	}

	iter, err := repo.Branches()
	if err != nil {
		return nil, err
	}
	out := []BranchInfo{}
	err = iter.ForEach(func(ref *plumbing.Reference) error {
		bi := BranchInfo{Name: ref.Name().Short(), Hash: ref.Hash().String()}
		if c, err := repo.CommitObject(ref.Hash()); err == nil {
			bi.LastCommit = c.Committer.When.Format(time.RFC3339)
			bi.Subject = firstLine(c.Message)
		}
		if bi.Name == defName {
			bi.IsDefault = true
		}
		out = append(out, bi)
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].IsDefault != out[j].IsDefault {
			return out[i].IsDefault
		}
		return out[i].LastCommit > out[j].LastCommit
	})
	return out, nil
}

// GenerateGraph は選択ブランチ + 期間の履歴から Mermaid gitGraph マークダウンを生成する。
func (g *GitService) GenerateGraph(req GraphRequest) (GraphResult, error) {
	repo, err := g.ensureRepo(req.Repo)
	if err != nil {
		return GraphResult{}, err
	}

	// tip 解決（重複除去・入力順を保持＝先頭が基準）。
	tips := []branchTip{}
	seenName := map[string]bool{}
	for _, name := range req.Branches {
		if name == "" || seenName[name] {
			continue
		}
		seenName[name] = true
		ref, err := repo.Reference(plumbing.NewBranchReferenceName(name), true)
		if err != nil {
			return GraphResult{}, fmt.Errorf("ブランチ %q が見つかりません: %w", name, err)
		}
		tips = append(tips, branchTip{Name: name, Hash: ref.Hash().String()})
	}
	if len(tips) == 0 {
		return GraphResult{}, errors.New("ブランチが選択されていません")
	}

	// tip から親方向へ BFS してコミットを収集（走査上限あり）。
	const maxVisit = 50000
	commits := make([]gcommit, 0, 1024)
	visited := map[string]bool{}
	queue := make([]plumbing.Hash, 0, len(tips))
	for _, t := range tips {
		queue = append(queue, plumbing.NewHash(t.Hash))
	}
	for len(queue) > 0 && len(visited) < maxVisit {
		h := queue[0]
		queue = queue[1:]
		hs := h.String()
		if visited[hs] {
			continue
		}
		visited[hs] = true
		c, err := repo.CommitObject(h)
		if err != nil {
			continue
		}
		parents := make([]string, 0, len(c.ParentHashes))
		for _, p := range c.ParentHashes {
			parents = append(parents, p.String())
			queue = append(queue, p)
		}
		commits = append(commits, gcommit{
			Hash:    hs,
			Parents: parents,
			When:    c.Committer.When,
			Subject: firstLine(c.Message),
		})
	}

	from, to, err := parseWindow(req.AllPeriod, req.From, req.To)
	if err != nil {
		return GraphResult{}, err
	}

	maxCommits := req.MaxCommits
	if maxCommits <= 0 {
		maxCommits = 300
	}
	src, count := buildGitGraph(commits, tips, from, to, req.Orientation, maxCommits)

	// Mermaid を含むマークダウン文書として返す（プレビューはこのブロックを描画する）。
	md := "# Git Graph\n\n```mermaid\n" + src + "```\n"
	return GraphResult{Markdown: md, CommitCount: count}, nil
}

// parseWindow は期間指定を time.Time に変換する。
// allPeriod なら両端ゼロ値。日付のみ（YYYY-MM-DD）はローカルタイムで解釈し、
// to は当日の終端（23:59:59）に丸める。
func parseWindow(allPeriod bool, fromStr, toStr string) (time.Time, time.Time, error) {
	if allPeriod {
		return time.Time{}, time.Time{}, nil
	}
	var from, to time.Time
	if s := strings.TrimSpace(fromStr); s != "" {
		t, err := time.ParseInLocation("2006-01-02", s, time.Local)
		if err != nil {
			return from, to, fmt.Errorf("開始日の形式が不正です: %w", err)
		}
		from = t
	}
	if s := strings.TrimSpace(toStr); s != "" {
		t, err := time.ParseInLocation("2006-01-02", s, time.Local)
		if err != nil {
			return from, to, fmt.Errorf("終了日の形式が不正です: %w", err)
		}
		to = t.Add(24*time.Hour - time.Second)
	}
	return from, to, nil
}

// ensureRepo はキャッシュ済みなら fetch、無ければ mirror クローンして repo を返す。
func (g *GitService) ensureRepo(req RepoRequest) (*git.Repository, error) {
	if strings.TrimSpace(req.URL) == "" {
		return nil, errors.New("リポジトリ URL が指定されていません")
	}
	auth, err := buildAuth(req)
	if err != nil {
		return nil, err
	}

	dir := filepath.Join(g.cacheDir, hashURL(req.URL))
	if _, statErr := os.Stat(filepath.Join(dir, "HEAD")); statErr == nil {
		if repo, err := git.PlainOpen(dir); err == nil {
			ferr := repo.Fetch(&git.FetchOptions{
				RefSpecs: []config.RefSpec{"+refs/heads/*:refs/heads/*"},
				Auth:     auth,
				Force:    true,
				Tags:     git.NoTags,
			})
			// 既に最新なら正常。それ以外のフェッチ失敗は既存オブジェクトで続行する。
			if ferr != nil && !errors.Is(ferr, git.NoErrAlreadyUpToDate) {
				// ネットワーク不通などでも、キャッシュがあれば表示は継続できる。
			}
			return repo, nil
		}
		// 開けない壊れたキャッシュは作り直す。
		_ = os.RemoveAll(dir)
	}

	if err := os.MkdirAll(g.cacheDir, 0755); err != nil {
		return nil, err
	}
	_ = os.RemoveAll(dir) // 途中まで残った不完全なクローンを掃除
	repo, err := git.PlainClone(dir, true, &git.CloneOptions{
		URL:    req.URL,
		Auth:   auth,
		Mirror: true,
		Tags:   git.NoTags,
	})
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, fmt.Errorf("クローンに失敗しました: %w", err)
	}
	return repo, nil
}

// buildAuth は URL 形式と authType から go-git の認証方式を組み立てる。
func buildAuth(req RepoRequest) (transport.AuthMethod, error) {
	if isSSHURL(req.URL) {
		user := sshUser(req.URL)
		switch req.AuthType {
		case "sshPassword":
			a := &gitssh.Password{User: user, Password: req.Password}
			if req.Insecure {
				a.HostKeyCallback = ssh.InsecureIgnoreHostKey()
			}
			return a, nil
		case "sshAgent":
			a, err := gitssh.NewSSHAgentAuth(user)
			if err != nil {
				return nil, fmt.Errorf("ssh-agent に接続できません: %w", err)
			}
			if req.Insecure {
				a.HostKeyCallback = ssh.InsecureIgnoreHostKey()
			}
			return a, nil
		default: // "sshKey" ほか SSH の既定は鍵認証
			pem, err := readSSHKey(req)
			if err != nil {
				return nil, err
			}
			a, err := gitssh.NewPublicKeys(user, pem, req.Passphrase)
			if err != nil {
				return nil, fmt.Errorf("SSH 鍵の読み込みに失敗しました: %w", err)
			}
			if req.Insecure {
				a.HostKeyCallback = ssh.InsecureIgnoreHostKey()
			}
			return a, nil
		}
	}

	// HTTP: 認証情報があれば Basic 認証。
	if req.Username != "" || req.Password != "" {
		return &githttp.BasicAuth{Username: req.Username, Password: req.Password}, nil
	}
	return nil, nil
}

// readSSHKey は SSH 秘密鍵を keyData（ペースト）→ keyPath →既定パス の順で読む。
func readSSHKey(req RepoRequest) ([]byte, error) {
	if strings.TrimSpace(req.KeyData) != "" {
		return []byte(req.KeyData), nil
	}
	if p := strings.TrimSpace(req.KeyPath); p != "" {
		return os.ReadFile(expandHome(p))
	}
	// 既定鍵を順に試す。
	home, _ := os.UserHomeDir()
	for _, name := range []string{"id_ed25519", "id_rsa", "id_ecdsa"} {
		p := filepath.Join(home, ".ssh", name)
		if b, err := os.ReadFile(p); err == nil {
			return b, nil
		}
	}
	return nil, errors.New("SSH 秘密鍵が見つかりません（鍵パスまたは鍵内容を指定してください）")
}

// isSSHURL は URL が SSH（ssh:// or scp 形式 user@host:path）かを判定する。
func isSSHURL(u string) bool {
	u = strings.TrimSpace(u)
	if strings.HasPrefix(u, "ssh://") {
		return true
	}
	if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
		return false
	}
	if i := strings.Index(u, "@"); i > 0 {
		if strings.Contains(u[i+1:], ":") {
			return true
		}
	}
	return false
}

// sshUser は URL から SSH ユーザー名を取り出す（無ければ "git"）。
func sshUser(u string) string {
	u = strings.TrimSpace(u)
	u = strings.TrimPrefix(u, "ssh://")
	if i := strings.Index(u, "@"); i > 0 {
		return u[:i]
	}
	return "git"
}

// expandHome は先頭の ~ をホームディレクトリへ展開する。
func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, strings.TrimPrefix(p, "~"))
		}
	}
	return p
}

// hashURL は URL をキャッシュ用ディレクトリ名（sha1 hex）に変換する。
func hashURL(u string) string {
	sum := sha1.Sum([]byte(strings.TrimSpace(u)))
	return hex.EncodeToString(sum[:])
}
