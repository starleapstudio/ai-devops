// Package gitssh is the inbound Git-over-SSH adapter: public-key auth against
// registered user keys, then git-upload-pack / git-receive-pack with the same
// repository ACL as Git Smart HTTP and the repos API.
package gitssh
