package luapretext

import "sync"

// preparedRegistry maps Lua table pointers to Go *PreparedText pointers.
// This avoids the need for Lua userdata while keeping Go pointers reachable.
var preparedRegistry sync.Map

// preparedWithSegsRegistry maps Lua table pointers to Go *PreparedTextWithSegments pointers.
var preparedWithSegsRegistry sync.Map
