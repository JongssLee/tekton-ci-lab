// tekton-ci-lab: Tekton 시리즈 실습용 작은 HTTP 서버.
//
//	go run . -version    버전 출력
//	go run . -addr :8080 서버 실행 (GET /hello?name=..., GET /healthz)
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

// version은 빌드할 때 -ldflags "-X main.version=..."로 바꾼다.
var version = "dev"

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("tekton-ci-lab", version)
		return
	}

	log.Printf("tekton-ci-lab %s listening on %s", version, *addr)
	log.Fatal(http.ListenAndServe(*addr, newMux()))
}
