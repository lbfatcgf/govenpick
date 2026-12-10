package internal

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/lbfatcgf/govenpick/internal/versiontag"
)

// listRemoteURL 和 listRemoteClient 单独定义，方便测试时替换。
var (
	listRemoteURL    = "https://go.dev/dl/?mode=json&include=all"
	listRemoteClient = &http.Client{Timeout: 60 * time.Second}
)

// listRemote 请求 Go 官方版本列表并解析为 VersionTagElement 切片。
func listRemote() ([]versiontag.VersionTagElement, error) {
	resp, err := listRemoteClient.Get(listRemoteURL)
	if err != nil {
		return nil, fmt.Errorf("请求版本列表失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("请求版本列表失败: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取版本列表失败: %w", err)
	}

	var list []versiontag.VersionTagElement
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, fmt.Errorf("解析版本列表失败: %w", err)
	}
	if list == nil {
		list = []versiontag.VersionTagElement{}
	}
	return list, nil
}
