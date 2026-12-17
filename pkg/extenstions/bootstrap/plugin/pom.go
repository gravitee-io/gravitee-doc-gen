// Copyright (C) 2015 The Gravitee team (http://gravitee.io)
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//         http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package plugin

import (
	"encoding/xml"
	"fmt"
	"os"
	"strings"
)

// PomFile is the Maven project file of the plugin, relative to the plugin (or module) directory.
const PomFile = "pom.xml"

// pom holds what the release publishes the plugin with: its own artifactId (not the parent's) and the folder of
// download.gravitee.io the zip goes to.
type pom struct {
	ArtifactID        string `xml:"artifactId"`
	PublishFolderPath string `xml:"properties>publish-folder-path"`
}

// DownloadPath is where the release publishes the plugin on download.gravitee.io: <publish-folder-path>/<artifactId>,
// as read from the given pom. It is empty when the pom is missing or does not set both, when the folder is inherited
// from a parent pom for instance.
func DownloadPath(pomFile string) string {
	content, err := os.ReadFile(pomFile)
	if err != nil {
		return ""
	}
	var p pom
	if err := xml.Unmarshal(content, &p); err != nil {
		fmt.Printf("Warning: cannot read %s, no download path: %v\n", pomFile, err)
		return ""
	}
	artifactID := strings.TrimSpace(p.ArtifactID)
	folder := strings.Trim(strings.TrimSpace(p.PublishFolderPath), "/")
	if artifactID == "" || folder == "" || strings.Contains(artifactID+folder, "${") {
		return ""
	}
	return folder + "/" + artifactID
}
