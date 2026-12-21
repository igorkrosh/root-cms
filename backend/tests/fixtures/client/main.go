package main

import (
	"example.com/client/extension"

	"github.com/igorkrosh/root-cms/backend/cms"
)

func main() {
	cms.Run(extension.Extension{})
}
