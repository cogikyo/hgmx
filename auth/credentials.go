package auth

import "github.com/cogikyo/hgmx/credential"

var KeyCredential = credential.Definition{
	Name:    "auth-key",
	Env:     "HGMX_AUTH_KEY",
	Purpose: "Sign account verification codes and sign-in links.",
	Source:  credential.Generate{Bytes: 32},
}

// EnrollCredential is the requester's Ed25519 seed for [EnrollerFromEnv]; sites never read it.
var EnrollCredential = credential.Definition{
	Name:    "enroll-key",
	Env:     "HGMX_ENROLL_KEY",
	Purpose: "Sign requests that start passkey setup for keyless owners of sibling private sites.",
	Source:  credential.Generate{Bytes: 32},
}

var GoogleCredential = credential.Definition{
	Name:    "google-client-secret",
	Env:     "HGMX_GOOGLE_CLIENT_SECRET",
	Purpose: "Authenticate the Google sign-in OAuth client.",
	Source:  credential.Issued{Format: "Google web OAuth client secret; commonly GOCSPX-"},
	Check:   "google",
}
