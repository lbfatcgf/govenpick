package internal

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/lbfatcgf/govenpick/internal/versiontag"
)

func listRemote() {
	// GET https://go.dev/dl/?mode=json&include=all
	fmt.Println("请求中...")
	resp, err := http.Get("https://go.dev/dl/?mode=json&include=all")
	if err != nil {
		fmt.Println("请求失败:", err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	vl := make([]versiontag.VersionTagElement, 0)
	err = json.Unmarshal(body, &vl)
	if err != nil {
		panic(err)
	}
	for i := len(vl) - 1; i >= 0; i-- {
		fmt.Println(vl[i].Version)
	}
}
