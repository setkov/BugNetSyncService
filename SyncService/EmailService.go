package SyncService

import (
	"BugNetSyncService/Common"
	"crypto/tls"
	"log"
	"strconv"
	"sync"

	"gopkg.in/gomail.v2"
)

type Email struct {
	To      []string
	Cc      []string
	Bcc     []string
	Subject string
	Body    string
}

type EmailService struct {
	from    string
	queue   chan *Email
	dialer  *gomail.Dialer
	wg      sync.WaitGroup
	enabled bool

	closeOnce sync.Once
	queueMu   sync.RWMutex
	closed    bool
}

// New email service
// Never returns nil: on configuration error returns disabled service and error
func NewEmailService(smtpHost string, smtpPort string, smtpUser string, smtpPass string, fromEmail string) (*EmailService, error) {
	service := &EmailService{from: fromEmail}

	port, err := strconv.Atoi(smtpPort)
	if err != nil {
		return service, Common.NewError("EmailService wrong SMTP port '" + smtpPort + "'. " + err.Error())
	}
	if smtpHost == "" || fromEmail == "" {
		return service, Common.NewError("EmailService smtp host or from email is empty")
	}

	service.queue = make(chan *Email, 50)
	service.dialer = gomail.NewDialer(smtpHost, port, smtpUser, smtpPass)
	service.dialer.TLSConfig = &tls.Config{InsecureSkipVerify: true} // отключить проверку сертификата (нужно для внутреннего сервера mail.md.it-serv.ru")
	service.enabled = true

	log.Print("EmailService starting")
	service.wg.Add(1)
	go service.worker()

	return service, nil
}

// Queue email to send
// Safe after Close: returns error instead of panic
func (s *EmailService) Queue(email *Email) error {
	if s == nil || !s.enabled {
		log.Print("EmailService disabled, skip email")
		return nil
	}

	s.queueMu.RLock()
	defer s.queueMu.RUnlock()

	if s.closed {
		return Common.NewError("EmailService queue is closed")
	}
	select {
	case s.queue <- email:
		log.Print("EmailService add email to queue successfully")
		return nil
	default:
		return Common.NewError("EmailService queue is full")
	}
}

// Close email service
// Idempotent: safe for disabled service and repeated call
func (s *EmailService) Close() {
	if s == nil {
		return
	}

	s.closeOnce.Do(func() {
		if !s.enabled {
			log.Print("EmailService disabled, nothing to close")
			return
		}

		s.queueMu.Lock()
		s.closed = true
		close(s.queue)
		s.queueMu.Unlock()

		s.wg.Wait()
		log.Print("EmailService stopped")
	})
}

func (s *EmailService) worker() {
	defer s.wg.Done()

	log.Print("EmailService starting worker")
	for email := range s.queue {
		s.send(email)
	}
	log.Print("EmailService ending, chan closed")
}

func (s *EmailService) send(email *Email) {
	log.Print("EmailService send email: ", email)

	m := gomail.NewMessage()
	m.SetHeader("From", s.from)
	m.SetHeader("To", email.To...)
	m.SetHeader("Cc", email.Cc...)
	m.SetHeader("Bcc", email.Bcc...)
	m.SetHeader("Subject", email.Subject)
	m.SetBody("text/html", email.Body)

	if err := s.dialer.DialAndSend(m); err != nil {
		log.Print("EmailService send email failed: ", err)
		return
	}
	log.Print("EmailService send email successfully")
}
