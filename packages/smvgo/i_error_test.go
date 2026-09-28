package smvgo

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"testing"
)

type implementError struct {
	message string
}

func (iE implementError) Error() string {
	return fmt.Sprintf("ImplementError{message: %s}", iE.message)
}

func TestIErrorFuncError(t *testing.T) {
	// Success
	iE := implementError{message: "Ops"}
	assert.Equal(t, "ImplementError{message: Ops}", iE.Error())
}
