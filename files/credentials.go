package files

import "github.com/cogikyo/hgmx/credential"

// KeyIDCredential is the access key ID that signs storage requests.
var KeyIDCredential = credential.Definition{
	Name:    "files-key-id",
	Env:     "HGMX_FILES_KEY_ID",
	Purpose: "Identify the S3 key that stores uploaded files.",
	Source:  credential.Issued{Format: "S3 access key ID"},
}

// SecretCredential is the secret for [KeyIDCredential].
var SecretCredential = credential.Definition{
	Name:    "files-secret-key",
	Env:     "HGMX_FILES_SECRET_KEY",
	Purpose: "Sign S3 requests for uploaded files.",
	Source:  credential.Issued{Format: "S3 secret access key"},
}
