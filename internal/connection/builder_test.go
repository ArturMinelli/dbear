package connection

import "testing"

func TestBuildConnectionString(t *testing.T) {
	cases := []struct {
		c    Connection
		want string
	}{
		{Connection{Type: TypePostgreSQL, Host: "h", Port: 5432, Username: "u", Password: "p@:/w", Database: "d"}, "postgres://u:p%40%3A%2Fw@h:5432/d"},
		{Connection{Type: TypeMySQL, Host: "::1", Port: 3306, Username: "u", Password: "p", Database: "d"}, "mysql://u:p@[::1]:3306/d"},
		{Connection{Type: TypeSQLite, Database: "/x.db"}, "sqlite:///x.db"},
	}
	for _, tc := range cases {
		got, err := BuildConnectionString(tc.c)
		if err != nil || got != tc.want {
			t.Errorf("got %q, %v; want %q", got, err, tc.want)
		}
	}
	if _, err := BuildConnectionString(Connection{Type: "x"}); err == nil {
		t.Error("expected error for unknown type")
	}
}
