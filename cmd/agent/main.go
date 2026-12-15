package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const version = "0.1.0"

type configFile struct {
	APIURL   string   `json:"apiUrl"`
	AgentID  int64    `json:"agentId"`
	Token    string   `json:"token"`
	Name     string   `json:"name"`
	Labels   []string `json:"labels"`
	WorkDir  string   `json:"workDir"`
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}
	switch os.Args[1] {
	case "version":
		fmt.Println("ai-devops-agent", version)
	case "register":
		if err := cmdRegister(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "register: %v\n", err)
			os.Exit(1)
		}
	case "run":
		if err := cmdRun(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "run: %v\n", err)
			os.Exit(1)
		}
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "未知命令: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`ai-devops-agent — 自托管管道执行 Agent

用法:
  agent version
  agent register --url <API> --token <TOKEN> --name <NAME> [--labels a,b] [--config PATH]
  agent run [--config PATH]

安装与注册说明见仓库 docs/agent-install.md。
Compose 默认不启动本进程；可选: docker compose --profile demo up`)
}

func flagValue(args []string, name string) (string, []string) {
	out := make([]string, 0, len(args))
	var val string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == name && i+1 < len(args) {
			val = args[i+1]
			i++
			continue
		}
		if strings.HasPrefix(a, name+"=") {
			val = strings.TrimPrefix(a, name+"=")
			continue
		}
		out = append(out, a)
	}
	return val, out
}

func defaultConfigPath() string {
	if v := os.Getenv("AGENT_CONFIG"); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".ai-devops-agent", "config.json")
}

func cmdRegister(args []string) error {
	url, args := flagValue(args, "--url")
	token, args := flagValue(args, "--token")
	name, args := flagValue(args, "--name")
	labelsStr, args := flagValue(args, "--labels")
	cfgPath, args := flagValue(args, "--config")
	_ = args
	if url == "" {
		url = os.Getenv("API_URL")
	}
	if cfgPath == "" {
		cfgPath = defaultConfigPath()
	}
	if url == "" || token == "" || name == "" {
		return fmt.Errorf("需要 --url --token --name")
	}
	var labels []string
	if labelsStr != "" {
		for _, p := range strings.Split(labelsStr, ",") {
			p = strings.TrimSpace(p)
			if p != "" {
				labels = append(labels, p)
			}
		}
	}
	body, _ := json.Marshal(map[string]any{
		"token": token, "name": name, "labels": labels,
	})
	res, err := http.Post(strings.TrimRight(url, "/")+"/agent/v1/register", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d: %s", res.StatusCode, string(raw))
	}
	var resp struct {
		Agent struct {
			ID     int64    `json:"id"`
			Name   string   `json:"name"`
			Labels []string `json:"labels"`
		} `json:"agent"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return err
	}
	cfg := configFile{
		APIURL:  strings.TrimRight(url, "/"),
		AgentID: resp.Agent.ID,
		Token:   resp.Token,
		Name:    resp.Agent.Name,
		Labels:  resp.Agent.Labels,
		WorkDir: filepath.Join(filepath.Dir(cfgPath), "work"),
	}
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	if err := os.WriteFile(cfgPath, b, 0o600); err != nil {
		return err
	}
	fmt.Printf("已注册 Agent #%d，配置写入 %s\n请妥善保存 token（仅此一次明文写入配置文件）。\n", cfg.AgentID, cfgPath)
	return nil
}

func loadConfig(path string) (configFile, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return configFile{}, err
	}
	var c configFile
	if err := json.Unmarshal(b, &c); err != nil {
		return configFile{}, err
	}
	if c.APIURL == "" || c.Token == "" {
		return configFile{}, fmt.Errorf("配置缺少 apiUrl/token")
	}
	if c.WorkDir == "" {
		c.WorkDir = filepath.Join(filepath.Dir(path), "work")
	}
	return c, nil
}

func cmdRun(args []string) error {
	cfgPath, _ := flagValue(args, "--config")
	if cfgPath == "" {
		cfgPath = defaultConfigPath()
	}
	cfg, err := loadConfig(cfgPath)
	if err != nil {
		return fmt.Errorf("读取配置 %s: %w（请先 register）", cfgPath, err)
	}
	client := &http.Client{Timeout: 60 * time.Second}
	fmt.Printf("agent %s (#%d) 轮询 %s …\n", cfg.Name, cfg.AgentID, cfg.APIURL)
	for {
		_ = postJSON(client, cfg, "/agent/v1/heartbeat", map[string]string{"status": "online"})
		job, status, err := pollJob(client, cfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "poll: %v\n", err)
			time.Sleep(3 * time.Second)
			continue
		}
		if status == http.StatusNoContent || job == nil {
			continue
		}
		fmt.Printf("领取 job #%d (%s @ %s)\n", job.JobID, job.RepoName, job.CommitSHA[:min(7, len(job.CommitSHA))])
		ok := runJob(client, cfg, *job)
		statusStr := "succeeded"
		if !ok {
			statusStr = "failed"
		}
		_ = postJSON(client, cfg, fmt.Sprintf("/agent/v1/jobs/%d/complete", job.JobID), map[string]string{"status": statusStr})
		_ = postJSON(client, cfg, "/agent/v1/heartbeat", map[string]string{"status": "online"})
	}
}

type flatStep struct {
	Index   int    `json:"index"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Script  string `json:"script,omitempty"`
	Publish []struct {
		Path string `json:"path"`
		Name string `json:"name"`
	} `json:"publish,omitempty"`
}

type jobPayload struct {
	JobID      int64             `json:"jobId"`
	CommitSHA  string            `json:"commitSha"`
	Branch     string            `json:"branch"`
	CloneURL   string            `json:"cloneUrl"`
	ProjectKey string            `json:"projectKey"`
	RepoName   string            `json:"repoName"`
	Env        map[string]string `json:"env"`
	Steps      []flatStep        `json:"steps"`
}

func pollJob(client *http.Client, cfg configFile) (*jobPayload, int, error) {
	req, err := http.NewRequest(http.MethodPost, cfg.APIURL+"/agent/v1/jobs/poll", strings.NewReader("{}"))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNoContent {
		return nil, res.StatusCode, nil
	}
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 300 {
		return nil, res.StatusCode, fmt.Errorf("HTTP %d: %s", res.StatusCode, string(raw))
	}
	var job jobPayload
	if err := json.Unmarshal(raw, &job); err != nil {
		return nil, res.StatusCode, err
	}
	return &job, res.StatusCode, nil
}

func runJob(client *http.Client, cfg configFile, job jobPayload) bool {
	ws := filepath.Join(cfg.WorkDir, fmt.Sprintf("job-%d", job.JobID))
	_ = os.RemoveAll(ws)
	if err := os.MkdirAll(ws, 0o755); err != nil {
		_ = appendLog(client, cfg, job.JobID, 0, "mkdir workspace: "+err.Error()+"\n")
		return false
	}
	defer os.RemoveAll(ws)

	allOK := true
	for _, step := range job.Steps {
		_ = appendLog(client, cfg, job.JobID, step.Index, fmt.Sprintf("==> %s (%s)\n", step.Name, step.Kind))
		exit := 0
		switch step.Kind {
		case "checkout":
			exit = doCheckout(client, cfg, job, step.Index, ws)
		case "run":
			exit = doRun(client, cfg, job, step, ws)
		case "publish":
			if step.Script != "" {
				exit = doRun(client, cfg, job, flatStep{Index: step.Index, Name: step.Name, Kind: "run", Script: step.Script}, ws)
			}
			if exit == 0 {
				exit = doPublish(client, cfg, job, step, ws)
			}
		default:
			_ = appendLog(client, cfg, job.JobID, step.Index, "unknown step kind\n")
			exit = 1
		}
		_ = postJSON(client, cfg, fmt.Sprintf("/agent/v1/jobs/%d/steps/%d/complete", job.JobID, step.Index),
			map[string]any{"exitCode": exit})
		if exit != 0 {
			allOK = false
			break
		}
	}
	return allOK
}

func doCheckout(client *http.Client, cfg configFile, job jobPayload, stepIdx int, ws string) int {
	src := filepath.Join(ws, "src")
	cloneURL := job.CloneURL
	// embed agent token for Basic auth
	u := strings.TrimPrefix(cloneURL, "http://")
	u = strings.TrimPrefix(u, "https://")
	scheme := "http"
	if strings.HasPrefix(job.CloneURL, "https://") {
		scheme = "https"
	}
	authURL := fmt.Sprintf("%s://agent:%s@%s", scheme, cfg.Token, u)
	cmd := exec.Command("git", "clone", "--depth", "50", authURL, src)
	out, err := cmd.CombinedOutput()
	_ = appendLog(client, cfg, job.JobID, stepIdx, string(out))
	if err != nil {
		return 1
	}
	co := exec.Command("git", "-C", src, "checkout", job.CommitSHA)
	out2, err2 := co.CombinedOutput()
	_ = appendLog(client, cfg, job.JobID, stepIdx, string(out2))
	if err2 != nil {
		return 1
	}
	return 0
}

func doRun(client *http.Client, cfg configFile, job jobPayload, step flatStep, ws string) int {
	src := filepath.Join(ws, "src")
	if _, err := os.Stat(src); err != nil {
		// auto-checkout if YAML omitted checkout
		if doCheckout(client, cfg, job, step.Index, ws) != 0 {
			_ = appendLog(client, cfg, job.JobID, step.Index, "auto-checkout failed\n")
			return 1
		}
	}
	cmd := exec.Command("bash", "-lc", step.Script)
	cmd.Dir = src
	cmd.Env = os.Environ()
	for k, v := range job.Env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	cmd.Env = append(cmd.Env,
		"AIDEVOPS_JOB_ID="+fmt.Sprintf("%d", job.JobID),
		"AIDEVOPS_COMMIT="+job.CommitSHA,
		"AIDEVOPS_BRANCH="+job.Branch,
	)
	out, err := cmd.CombinedOutput()
	_ = appendLog(client, cfg, job.JobID, step.Index, string(out))
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode()
		}
		return 1
	}
	return 0
}

func doPublish(client *http.Client, cfg configFile, job jobPayload, step flatStep, ws string) int {
	src := filepath.Join(ws, "src")
	for _, p := range step.Publish {
		path := filepath.Join(src, filepath.FromSlash(p.Path))
		data, err := os.ReadFile(path)
		if err != nil {
			_ = appendLog(client, cfg, job.JobID, step.Index, "read "+p.Path+": "+err.Error()+"\n")
			return 1
		}
		name := p.Name
		if name == "" {
			name = filepath.Base(p.Path)
		}
		if err := uploadArtifact(client, cfg, job.JobID, name, data); err != nil {
			_ = appendLog(client, cfg, job.JobID, step.Index, "upload: "+err.Error()+"\n")
			return 1
		}
		_ = appendLog(client, cfg, job.JobID, step.Index, "published "+name+"\n")
	}
	return 0
}

func appendLog(client *http.Client, cfg configFile, jobID int64, step int, chunk string) error {
	return postJSON(client, cfg, fmt.Sprintf("/agent/v1/jobs/%d/steps/%d/log", jobID, step), map[string]string{"chunk": chunk})
}

func postJSON(client *http.Client, cfg configFile, path string, body any) error {
	b, _ := json.Marshal(body)
	req, err := http.NewRequest(http.MethodPost, cfg.APIURL+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		raw, _ := io.ReadAll(res.Body)
		return fmt.Errorf("HTTP %d: %s", res.StatusCode, string(raw))
	}
	return nil
}

func uploadArtifact(client *http.Client, cfg configFile, jobID int64, name string, data []byte) error {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("name", name)
	fw, err := w.CreateFormFile("file", name)
	if err != nil {
		return err
	}
	if _, err := fw.Write(data); err != nil {
		return err
	}
	_ = w.Close()
	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/agent/v1/jobs/%d/artifacts", cfg.APIURL, jobID), &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	req.Header.Set("Content-Type", w.FormDataContentType())
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		raw, _ := io.ReadAll(res.Body)
		return fmt.Errorf("HTTP %d: %s", res.StatusCode, string(raw))
	}
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
