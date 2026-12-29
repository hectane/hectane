package email

import (
	"fmt"
	"io"
	"mime"
	"net/mail"
	"net/textproto"
	"strings"
)

// Map of email headers.
type Headers map[string]string

// Write the headers to the specified io.Writer. RFC 2047 provides details on
// how non-ASCII characters should be encoded.
func (e Headers) Write(w io.Writer) error {
	for k, v := range e {
		value := mime.QEncoding.Encode("utf-8", v)
		if value != v {
			switch textproto.CanonicalMIMEHeaderKey(k) {
			case "From", "To", "Cc", "Bcc", "Reply-To", "Sender":
				// Encode display names separately so mailbox addresses and
				// list separators stay outside the encoded words.
				addrs, err := mail.ParseAddressList(v)
				if err != nil {
					return err
				}
				parts := make([]string, len(addrs))
				for i, addr := range addrs {
					parts[i] = addr.String()
				}
				value = strings.Join(parts, ", ")
			}
		}
		h := fmt.Sprintf("%s: %s\r\n", k, value)
		if _, err := w.Write([]byte(h)); err != nil {
			return err
		}
	}
	_, err := w.Write([]byte("\r\n"))
	return err
}
