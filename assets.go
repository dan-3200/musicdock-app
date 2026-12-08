package assets

import "embed"

//go:embed all:frontend/dist
var Frontend embed.FS

//go:embed all:img/*
var Resources embed.FS
