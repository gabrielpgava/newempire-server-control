package jobs

import "errors"

const AwaitingVerificationStep = "Waiting for Minecraft startup verification"

var ErrAwaitingVerification = errors.New("job awaits startup verification")
