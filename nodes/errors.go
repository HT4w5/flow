package nodes

import "errors"

var ErrExit = errors.New("exit node reached")
var ErrReturn = errors.New("return node reached")
