# tekton-ci-lab

Tekton 실습용 작은 Go HTTP 서버입니다. 표준 라이브러리만 씁니다.
A tiny Go HTTP server for Tekton hands-on labs (stdlib only).

```bash
git clone https://github.com/JongssLee/tekton-ci-lab.git
cd tekton-ci-lab

go test -v ./...                       # 테스트
TEST_DELAY=10s go test -v ./...        # TestSlow가 10초 기다리게 해서 테스트 시간을 늘린다
go build -ldflags "-X main.version=v0.1.0" -o bin/tekton-ci-lab .
./bin/tekton-ci-lab -version           # tekton-ci-lab v0.1.0
./bin/tekton-ci-lab -addr :8080        # GET /hello?name=..., GET /healthz
```

License: MIT
