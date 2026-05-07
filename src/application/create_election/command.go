package create_election

import "time"

// Command dados para RF03.
type Command struct {
	Name           string
	Start          time.Time
	End            time.Time
	CandidateNames []string
}
