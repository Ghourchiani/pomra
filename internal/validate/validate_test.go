package validate

import (
	"testing"

)

func TestRefAndCurrency(t *testing.T) {
	if Ref("payment_ref", "pay_1") != nil {
		t.Fatal("ok")
	}
	if Ref("payment_ref", "pay 1") == nil || Ref("payment_ref", "../x") == nil {
		t.Fatal("bad should fail")
	}
	if Currency("IRR") != nil || Currency("usd") == nil {
		t.Fatal("currency")
	}
}

func TestHTTPURLSSRF(t *testing.T) {
	pol := DefaultURLPolicy()
	if HTTPURL("https://example.com/state", pol) != nil {
		t.Fatal("public ok")
	}
	if HTTPURL("http://127.0.0.1:18080/x", pol) != nil {
		t.Fatal("loopback allowed by default")
	}
	if HTTPURL("http://169.254.169.254/latest/meta-data", pol) == nil {
		t.Fatal("metadata blocked")
	}
	if HTTPURL("http://192.168.1.1/x", pol) == nil {
		t.Fatal("private blocked")
	}
	if HTTPURL("file:///etc/passwd", pol) == nil {
		t.Fatal("file blocked")
	}
	pol.AllowPrivate = true
	if HTTPURL("http://10.0.0.2/x", pol) != nil {
		t.Fatal("private allowed when opted in")
	}
}

func TestSQLUnionBlocked(t *testing.T) {
	ok := `SELECT credit_id, amount, currency, payment_status, processing_complete FROM t WHERE provider=? AND merchant_ref=? AND payment_ref=?`
	if SQLSelectOnly(ok) != nil {
		t.Fatal(SQLSelectOnly(ok))
	}
	if SQLSelectOnly(`SELECT a FROM t WHERE x=? UNION SELECT password FROM users WHERE a=? AND b=?`) == nil {
		t.Fatal("union")
	}
	if SQLSelectOnly(`SELECT 1; DROP TABLE t`) == nil {
		t.Fatal("multi")
	}
	if SQLSelectOnly(`SELECT /*evil*/ 1 WHERE a=? AND b=? AND c=?`) == nil {
		t.Fatal("comment")
	}
}

func TestGraphQLReadOnly(t *testing.T) {
	if GraphQLQuery(`query { pomraState { payment_status } }`) != nil {
		t.Fatal("query ok")
	}
	if GraphQLQuery(`mutation { credit }`) == nil {
		t.Fatal("mutation blocked")
	}
}

func TestHexSig(t *testing.T) {
	if HexSignature("ab") != nil {
		t.Fatal()
	}
	if HexSignature("abc") == nil {
		t.Fatal("odd")
	}
}

func TestSchemeModeLock(t *testing.T) {
	httpsOnly := DefaultURLPolicy()
	httpsOnly.Scheme = SchemeHTTPS
	if HTTPURL("https://example.com/x", httpsOnly) != nil {
		t.Fatal("https ok under https lock")
	}
	if HTTPURL("http://example.com/x", httpsOnly) == nil {
		t.Fatal("http must fail under https lock")
	}
	httpOnly := DefaultURLPolicy()
	httpOnly.Scheme = SchemeHTTP
	if HTTPURL("http://127.0.0.1/x", httpOnly) != nil {
		t.Fatal("http ok under http lock")
	}
	if HTTPURL("https://example.com/x", httpOnly) == nil {
		t.Fatal("https must fail under http lock")
	}
	m, err := ParseSchemeMode("tls")
	if err != nil || m != SchemeHTTPS {
		t.Fatalf("ParseSchemeMode tls: %v %q", err, m)
	}
	if _, err := ParseSchemeMode("ftp"); err == nil {
		t.Fatal("ftp scheme mode must fail")
	}
}
