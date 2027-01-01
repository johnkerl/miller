package entrypoint

import (
	// Windows has no timezone database for Go programs to read, so without
	// this, names such as "America/Sao_Paulo" only work if Go is installed.
	_ "time/tzdata"
)
