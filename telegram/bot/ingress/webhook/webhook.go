// Package webhook implements synchronous HTTP Bot API update admission.
package webhook

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"

	"github.com/mymmrac/telego"
	"github.com/notrodans/noxrail/telegram/bot/ingress"
)

const defaultMaxBodyBytes int64 = 4 << 20
const secretHeader = "X-Telegram-Bot-Api-Secret-Token"

var secretPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,256}$`)

// Options configures authentication, request size and failure reporting.
// A zero MaxBodyBytes uses the default limit.
type Options struct {
	Secret       string
	MaxBodyBytes int64
	OnError      ingress.OnError
}

// New returns a handler whose success response follows successful dispatch.
// The application separately configures Telegram's setWebhook for this URL.
func New(dispatch ingress.Dispatch, opts Options) (http.Handler, error) {
	if dispatch == nil {
		return nil, errors.New("webhook: nil dispatcher")
	}
	if !secretPattern.MatchString(opts.Secret) {
		return nil, errors.New("webhook: invalid secret token")
	}
	if opts.MaxBodyBytes < 0 {
		return nil, errors.New("webhook: negative body limit")
	}
	if opts.MaxBodyBytes == 0 {
		opts.MaxBodyBytes = defaultMaxBodyBytes
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.Header.Get(secretHeader)), []byte(opts.Secret)) != 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, opts.MaxBodyBytes))
		if err != nil {
			var max *http.MaxBytesError
			if errors.As(err, &max) {
				w.WriteHeader(http.StatusRequestEntityTooLarge)
			} else {
				w.WriteHeader(http.StatusBadRequest)
			}
			return
		}
		var update telego.Update
		if err = json.Unmarshal(data, &update); err != nil || update.UpdateID <= 0 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if err = dispatch(r.Context(), update); err != nil {
			ingress.Report(r.Context(), opts.OnError, update.UpdateID, err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}), nil
}
