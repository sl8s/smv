package smvgo

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestLocalErrorFuncError(t *testing.T) {
	// Success
	lE := localError{
		source:     "LocalErrorTest",
		enumGuilty: enumGuilty{value: "Developer"},
		message:    "Ops",
	}
	assert.Equal(
		t,
		"LocalError{source: LocalErrorTest, enumGuilty: Developer, message: Ops}",
		lE.Error(),
	)
}

func TestLocalErrorFuncEnumGuilty(t *testing.T) {
	// Success
	lE := localError{
		source:     "LocalErrorTest",
		enumGuilty: enumGuilty{value: "Developer"},
		message:    "Ops",
	}
	assert.Equal(
		t,
		enumGuilty{value: "Developer"},
		lE.EnumGuilty(),
	)
}

func TestLocalErrorFuncMessage(t *testing.T) {
	// Success
	lE := localError{
		source:     "LocalErrorTest",
		enumGuilty: enumGuilty{value: "Developer"},
		message:    "Ops",
	}
	assert.Equal(
		t,
		"Ops",
		lE.Message(),
	)
}

func TestLocalErrorFuncNewLocalError(t *testing.T) {
	// Success
	nLE := NewLocalError(
		"LocalErrorTest",
		enumGuilty{value: "Developer"},
		"Ops",
	)
	assert.Equal(
		t,
		localError{
			source:     "LocalErrorTest",
			enumGuilty: enumGuilty{value: "Developer"},
			message:    "Ops",
		},
		nLE,
	)
}
