package Tasks

import (
	"fmt"
	"os"
	"project/checksum"
	"project/fsmodel"
	"project/scan"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: checksums <directory>")
		return
	}

	root := os.Args[1]
	builder := fsmodel.NewDirBuilder(false)
	tree, err := builder.Build(root)
	if err != nil {
		panic(err)
	}

	reporter := scan.NewProgressReporter()
	hashWriter := scan.NewHashStreamWriter(checksum.NewMD5(), os.Stdout)
	hashWriter.Register(reporter)

	fmt.Println("Starting checksum scan...")
	tree.Accept(hashWriter)
	fmt.Println("\nDone.")
}
