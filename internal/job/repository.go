package job

type Repository struct {
    mu   sync.RWMutex
    jobs map[string]Job
}