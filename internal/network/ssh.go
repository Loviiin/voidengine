package network

import (
	"log"

	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
)

// SSHTransport implementa a interface Transport definida na arquitetura.
type SSHTransport struct {
	server   *ssh.Server
	sessions chan Session
}

// Listen inicia o servidor SSH e retorna um canal de novas sessões.
func (t *SSHTransport) Listen(addr string) (<-chan Session, error) {
	t.sessions = make(chan Session, 100)

	s, err := wish.NewServer(
		wish.WithAddress(addr),
		wish.WithHostKeyPath("id_rsa"), // Em produção, aponte para um diretório seguro
		wish.WithMiddleware(
			func(h ssh.Handler) ssh.Handler {
				return func(s ssh.Session) {
					log.Printf("Jogador conectado: %s", s.RemoteAddr())

					wrappedSession := &sshSessionWrapper{
						Session: s,
					}

					t.sessions <- wrappedSession

					<-s.Context().Done()
					
					log.Printf("Jogador desconectado: %s", s.RemoteAddr())
				}
			},
		),
	)

	if err != nil {
		return nil, err
	}
	t.server = s

	// Inicia o servidor em uma goroutine para não travar a execução do Game Loop
	go func() {
		log.Printf("Servidor SSH escutando em %s", addr)

		if err := t.server.ListenAndServe(); err != nil && err != ssh.ErrServerClosed {
			log.Printf("Erro no servidor SSH: %v", err)
		}
	}()

	return t.sessions, nil
}

// Close encerra o servidor SSH e fecha o canal de sessões.
func (t *SSHTransport) Close() error {
	if t.sessions != nil {
		close(t.sessions)
	}
	if t.server != nil {
		return t.server.Close()
	}
	return nil
}

// ---------------------------------------------------------
// Wrapper Privado para implementar a interface Session
// ---------------------------------------------------------

// sshSessionWrapper adapta ssh.Session para network.Session.
type sshSessionWrapper struct {
	ssh.Session
}

// WindowSize extrai as dimensões do terminal do PTY do cliente.
func (w *sshSessionWrapper) WindowSize() (width, height int) {
	ptyReq, _, isPty := w.Session.Pty()
	if !isPty {
		return 80, 24
	}
	return ptyReq.Window.Width, ptyReq.Window.Height
}
