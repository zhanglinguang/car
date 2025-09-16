package main

import (
	"car/app/usercenter/cmd/api/internal/config"
	"car/app/usercenter/cmd/api/internal/handler"
	"car/app/usercenter/cmd/api/internal/svc"
	"flag"
	"fmt"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
	"net/http"
)

var configFile = flag.String("f", "etc/usercenter.yaml", "the config file")

func main() {
	flag.Parse()
	var c config.Config
	conf.MustLoad(*configFile, &c)
	//unauthorizedCallback := func(w http.ResponseWriter, r *http.Request, err error) {
	//	w.Header().Set("Content-Type", "application/json")
	//	w.WriteHeader(http.StatusOK)
	//	w.Write([]byte(`{"code":401,"msg":"未登录或身份验证失败","data":null}`))
	//}
	//server := rest.MustNewServer(c.RestConf, rest.WithCors())
	//server := rest.MustNewServer(c.RestConf, rest.WithCors(), rest.WithUnauthorizedCallback(unauthorizedCallback))
	server := rest.MustNewServer(c.RestConf, rest.WithCustomCors(
		func(header http.Header) {
			header.Set("Access-Control-Allow-Origin", "*")
			header.Set("Access-Control-Allow-Headers", "Origin,Content-Type,Accept,Authorization,Idempotency-Key")
			header.Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
			header.Set("Access-Control-Allow-Credentials", "true")
		},
		func(w http.ResponseWriter) {
			// 对 OPTIONS 请求直接返回 200
			w.WriteHeader(http.StatusOK)
		},
	), rest.WithUnauthorizedCallback(
		func(w http.ResponseWriter, r *http.Request, err error) {
			httpx.WriteJson(w, http.StatusUnauthorized, map[string]string{
				"code": "401",
				"msg":  "请登录",
			})
		}))
	defer server.Stop()

	ctx := svc.NewServiceContext(c)

	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
