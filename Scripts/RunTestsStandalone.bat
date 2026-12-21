cd %1
go install github.com/jstemmer/go-junit-report/v2@latest
go test ./tests/... -v -timeout 1h 2>&1 | go-junit-report > ../testReport.xml