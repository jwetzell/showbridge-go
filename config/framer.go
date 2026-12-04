package config

type FramerConfig struct {
	Type   string `json:"type"`
	Params Params `json:"params,omitempty"`
}
