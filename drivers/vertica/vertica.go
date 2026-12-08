// Package vertica defines and registers usql's Vertica driver.
//
// See: https://github.com/vertica/vertica-sql-go
package vertica

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"strings"

	vertica "github.com/vertica/vertica-sql-go" // DRIVER
	"github.com/vertica/vertica-sql-go/logger"
	"github.com/xo/dburl"
	"github.com/xo/usql/drivers"
)

func init() {
	// turn off logging
	if os.Getenv("VERTICA_SQL_GO_LOG_LEVEL") == "" {
		logger.SetLogLevel(logger.NONE)
	}

	errCodeRE := regexp.MustCompile(`(?i)^\[([0-9a-z]+)\]\s+(.+)`)
	drivers.Register("vertica", drivers.Driver{
		Open: func(_ context.Context, u *dburl.URL, stdout, stderr func() io.Writer) (func(string, string) (*sql.DB, error), error) {
			return func(driver, dsn string) (*sql.DB, error) {
				v, err := url.Parse(dsn)
				if err != nil {
					return nil, err
				}
				q := v.Query()
				if name := q.Get("ca_path"); name != "" {
					if q.Get("tlsmode") != "server-strict" {
						return nil, errors.New("tlsmode must be set to server-strict: ca_path is set")
					}
					cfg := &tls.Config{
						ServerName: v.Hostname(),
					}
					if err := addCA(name, cfg); err != nil {
						return nil, err
					}
					// The name of the config comes from the host and the
					// file, so that a connection with another CA does not
					// replace the config of this one. vertica-sql-go looks
					// the name up in lower case.
					tlsName := fmt.Sprintf("usql-%x", sha256.Sum256([]byte(v.Hostname()+"\x00"+name)))
					if err := vertica.RegisterTLSConfig(tlsName, cfg); err != nil {
						return nil, err
					}
					q.Set("tlsmode", tlsName)
					v.RawQuery = q.Encode()
				}
				return sql.Open(driver, v.String())
			}, nil
		},
		Err: func(err error) (string, string) {
			msg := strings.TrimSpace(strings.TrimPrefix(err.Error(), "Error:"))
			if m := errCodeRE.FindStringSubmatch(msg); m != nil {
				return m[1], strings.TrimSpace(m[2])
			}
			return "", msg
		},
		IsPasswordErr: func(err error) bool {
			return strings.HasSuffix(strings.TrimSpace(err.Error()), "Invalid username or password")
		},
	})
}

// addCA adds the specified file name as a ca to the tls config.
func addCA(name string, cfg *tls.Config) error {
	pool := x509.NewCertPool()
	switch pem, err := os.ReadFile(name); {
	case err != nil:
		return err
	case !pool.AppendCertsFromPEM(pem):
		return fmt.Errorf("no PEM certificate in %s", name)
	}
	cfg.RootCAs = pool
	return nil
}
