package deploy

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// ScopeContainerNames gives every service that sets container_name a name tied
// to the app: "<app>" for the app service and "<app>-<service>" for the rest.
// Without it, two apps on one server collide on names like "nginx", whether
// they come from Ship's templates or from an AI-written plan.
//
// Services without container_name are left alone, because Compose already
// scopes those by project. If nothing needs to change, compose is returned as is.
func ScopeContainerNames(compose, appName string) (string, error) {
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(compose), &doc); err != nil {
		return "", fmt.Errorf("docker-compose.yml is not valid YAML: %w", err)
	}
	services, _ := doc["services"].(map[string]any)
	changed := false
	for name, v := range services {
		svc, ok := v.(map[string]any)
		if !ok {
			continue
		}
		cur, has := svc["container_name"]
		if !has {
			continue
		}
		want := appName + "-" + name
		if name == "app" {
			want = appName
		}
		if cur != want {
			svc["container_name"] = want
			changed = true
		}
	}
	if !changed {
		return compose, nil
	}
	out, err := yaml.Marshal(doc)
	if err != nil {
		return "", err
	}
	return string(out), nil
}
