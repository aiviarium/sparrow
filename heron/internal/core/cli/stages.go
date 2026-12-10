package cli

// The checks of Heron's own packages register their stages with the check
// pipeline when linked; the commands that check trees need all of them.
import (
	_ "github.com/aiviarium/sparrow/heron/internal/core/icon"
	_ "github.com/aiviarium/sparrow/heron/internal/core/lens"
	_ "github.com/aiviarium/sparrow/heron/internal/core/specmodel"
)
