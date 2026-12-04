package web

import "embed"

//go:embed index.html app.js style.css login.html login-en.html login.js repertoire.html repertoire.css repertoire.js
var Files embed.FS
