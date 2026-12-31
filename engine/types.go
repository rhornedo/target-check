package engine

// Cue times are integer milliseconds from the start of the recording.
type Cue struct {
	Start int    `json:"start"`
	End   int    `json:"end"`
	Text  string `json:"text"`
}

type Link struct {
	Source []int `json:"source"`
	Target []int `json:"target"`
}
type Issue struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Source  []int  `json:"source,omitempty"`
	Target  []int  `json:"target,omitempty"`
}
