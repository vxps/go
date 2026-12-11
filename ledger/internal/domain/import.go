package domain

type ImportError struct {
	Index   int
	Message string
}

type ImportResult struct {
	Accepted int
	Rejected int
	Errors   []ImportError
}
