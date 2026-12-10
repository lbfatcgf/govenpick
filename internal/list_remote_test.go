package internal

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListRemote(t *testing.T) {
	preserveGlobals(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"version":"go1.21.0","stable":true,"files":[{"filename":"go1.21.0.linux-amd64.tar.gz","os":"linux","arch":"amd64","version":"go1.21.0","sha256":"abc","size":123,"kind":"archive"}]}]`))
	}))
	t.Cleanup(srv.Close)
	listRemoteURL = srv.URL

	list, err := listRemote()
	if err != nil {
		t.Fatalf("listRemote() 出错: %v", err)
	}
	if len(list) != 1 || list[0].Version != "go1.21.0" || !list[0].Stable {
		t.Fatalf("listRemote() = %+v", list)
	}
	file := list[0].Files[0]
	if file.Filename != "go1.21.0.linux-amd64.tar.gz" || file.OS != "linux" || file.Sha256 != "abc" || file.Size != 123 {
		t.Fatalf("解析的文件信息不正确: %+v", file)
	}
}

func TestListRemoteEmptyList(t *testing.T) {
	preserveGlobals(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("null"))
	}))
	t.Cleanup(srv.Close)
	listRemoteURL = srv.URL

	list, err := listRemote()
	if err != nil {
		t.Fatalf("listRemote() 出错: %v", err)
	}
	if list == nil || len(list) != 0 {
		t.Fatalf("listRemote() = %+v, 期望空切片", list)
	}
}

func TestListRemoteHTTPError(t *testing.T) {
	preserveGlobals(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	listRemoteURL = srv.URL

	_, err := listRemote()
	if err == nil || !strings.Contains(err.Error(), "HTTP 500") {
		t.Fatalf("listRemote() = %v, 期望 HTTP 500 错误", err)
	}
}

func TestListRemoteInvalidJSON(t *testing.T) {
	preserveGlobals(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not json"))
	}))
	t.Cleanup(srv.Close)
	listRemoteURL = srv.URL

	_, err := listRemote()
	if err == nil || !strings.Contains(err.Error(), "解析版本列表失败") {
		t.Fatalf("listRemote() = %v, 期望解析错误", err)
	}
}

func TestListRemoteConnectionError(t *testing.T) {
	preserveGlobals(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()
	listRemoteURL = url

	_, err := listRemote()
	if err == nil || !strings.Contains(err.Error(), "请求版本列表失败") {
		t.Fatalf("listRemote() = %v, 期望连接错误", err)
	}
}
