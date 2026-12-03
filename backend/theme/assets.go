package theme

import (
	"crypto/sha256"
	"encoding/hex"
)

// assetVersion changes with the stylesheet, so a redeploy busts the browser
// cache without a manual query bump.
var assetVersion = func() string {
	sum := sha256.Sum256(CSS)
	return hex.EncodeToString(sum[:4])
}()

// AssetVersion is the cache-busting version of the theme assets.
func AssetVersion() string {
	return assetVersion
}
