// Control-plane components for chunks.cloud. A Minecraft PaaS provider.
// Copyright (C) 2027  Yannic Bastian Rieger
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	imagev1 "github.com/spacechunks/image/v1"
)

func main() {
	var (
		dir      = flag.String("dir", "dev/serverroot", "source directory to package as the image's root layer")
		out      = flag.String("out", "dev/image.tar.zst", "output path for the generated image artifact")
		tag      = flag.String("tag", "latest", "tag to assign to the manifest inside the oci layout")
		platform = flag.String("platform", "paper", "value for the image config's platform field")
		version  = flag.String("version", "", "value for the image config's version field")
		cmd      = flag.String("cmd", "java,-jar,server.jar,--nogui", "comma-separated command used to run the platform found in the root") //nolint:lll
	)
	flag.Parse()

	if err := run(*dir, *out, *tag, *platform, *version, *cmd); err != nil {
		log.Fatal(err)
	}
}

func run(dir, out, tag, platform, version, cmd string) error {
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return fmt.Errorf("mkdir out dir: %w", err)
	}

	f, err := os.Create(out)
	if err != nil {
		return fmt.Errorf("create out file: %w", err)
	}
	defer f.Close()

	cfg := imagev1.Config{
		Platform:  platform,
		CMD:       strings.Split(cmd, ","),
		Version:   version,
		CreatedBy: "genociartifact",
	}

	if err := imagev1.FromDirectory(dir, f, cfg, imagev1.WithTag(tag)); err != nil {
		return fmt.Errorf("from directory: %w", err)
	}

	fmt.Printf("wrote %s from %s, tag %q\n", out, dir, tag)
	return nil
}
