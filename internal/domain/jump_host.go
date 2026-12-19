package domain

type JumpHost struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Address        string `json:"address"`
	Port           int    `json:"port"`
	Username       string `json:"username"`
	AuthMethod     string `json:"auth_method"`
	HostKeyPolicy  string `json:"host_key_policy"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	PasswordSet    bool   `json:"password_set"`
	PrivateKeySet  bool   `json:"private_key_set"`
	PassphraseSet  bool   `json:"passphrase_set"`
}
