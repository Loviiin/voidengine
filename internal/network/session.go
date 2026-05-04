package network

type Session interface {
    Read(p []byte) (int, error)
    Write(p []byte) (int, error)
    WindowSize() (width, height int)
    Close() error
}
