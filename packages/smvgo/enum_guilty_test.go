package smvgo

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestEnumGuiltyFuncString(t *testing.T) {
	// Success
	eG := enumGuilty{value: "Test"}
	assert.Equal(t, "Test", eG.String())
}

func TestEnumGuiltyFuncDeveloperByEnumGuilty(t *testing.T) {
	// Success
	assert.Equal(t, enumGuilty{value: "Developer"}, DeveloperByEnumGuilty())
}

func TestEnumGuiltyFuncDeviceByEnumGuilty(t *testing.T) {
	// Success
	assert.Equal(t, enumGuilty{value: "Device"}, DeviceByEnumGuilty())
}

func TestEnumGuiltyFuncUserByEnumGuilty(t *testing.T) {
	// Success
	assert.Equal(t, enumGuilty{value: "User"}, UserByEnumGuilty())
}
