package memory_test

import (
	"testing"

	"github.com/notrodans/noxrail/telegram/bot/dialogue"
	"github.com/notrodans/noxrail/telegram/bot/dialogue/memory"
	"github.com/notrodans/noxrail/telegram/bot/dialogue/storetest"
)

func TestContract(t *testing.T) {
	storetest.Run(t, func(*testing.T) dialogue.Store { return memory.New() })
}
