package pdfmodel

// Field is a submitted answer positioned in the rotated page viewport.
type Field struct {
	Page    int     `json:"page"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Width   float64 `json:"width"`
	Height  float64 `json:"height"`
	Type    string  `json:"type"`
	Text    *string `json:"text,omitempty"`
	Checked *bool   `json:"checked,omitempty"`
	Image   []byte  `json:"image,omitempty"`
}
