package network

type Transport interface {
    Listen(addr string) (<-chan Session, error)
    Close() error
}
