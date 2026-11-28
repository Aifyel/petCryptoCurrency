package logger

import "testing"

func TestInitLoggerAndSync(t *testing.T) {
	for _, isProd := range []bool{false, true} {
		if err := InitLogger(isProd); err != nil {
			t.Fatalf("InitLogger(%t) error = %v", isProd, err)
		}
		if Log == nil {
			t.Fatalf("InitLogger(%t) left Log nil", isProd)
		}
		Sync()
	}
}
