{{/*
Prints the three standard labels of an object: name, part-of and managed-by.
Argument: dict "name" <string> "root" $
*/}}
{{- define "application.labels" -}}
app.kubernetes.io/name: {{ .name | quote }}
app.kubernetes.io/part-of: {{ .root.Release.Name | quote }}
app.kubernetes.io/managed-by: Helm
{{- end -}}

{{/*
Prints the label that a Deployment selector and a Service selector match on.
Argument: dict "name" <string>
*/}}
{{- define "application.selectorLabels" -}}
app.kubernetes.io/name: {{ .name | quote }}
{{- end -}}

{{/*
Prints the metadata of an object: name, release namespace and labels.
Argument: dict "name" <string> "root" $
*/}}
{{- define "application.metadata" -}}
name: {{ .name | quote }}
namespace: {{ .root.Release.Namespace | quote }}
labels:
  {{- include "application.labels" . | nindent 2 }}
{{- end -}}

{{/*
Prints the name of the ExternalSecret and of its target Secret for the
fromAWSSecretsManager env entries of a workload.
Argument: a workload entry
*/}}
{{- define "application.awsSecretsManagerName" -}}
{{- printf "%s-aws-secrets-manager" .name -}}
{{- end -}}

{{/*
Prints the env list of a container.
Argument: a workload entry. Prints nothing when the list is empty.
*/}}
{{- define "application.env" -}}
{{- $env := list -}}
{{- $w := . -}}
{{- range .env | default list -}}
  {{- if hasKey . "rawValue" -}}
    {{- $e := dict "name" .name -}}
    {{- if ne (toString .rawValue) "" -}}
      {{- $_ := set $e "value" (toString .rawValue) -}}
    {{- end -}}
    {{- $env = append $env $e -}}
  {{- else if hasKey . "fromGeneratedSecret" -}}
    {{- $env = append $env (dict "name" .name "valueFrom" (dict "secretKeyRef" (dict "name" .fromGeneratedSecret "key" "password"))) -}}
  {{- else if hasKey . "fromSecret" -}}
    {{- $env = append $env (dict "name" .name "valueFrom" (dict "secretKeyRef" (dict "name" .fromSecret.name "key" .fromSecret.key))) -}}
  {{- else if hasKey . "fromAWSSecretsManager" -}}
    {{- $env = append $env (dict "name" .name "valueFrom" (dict "secretKeyRef" (dict "name" (include "application.awsSecretsManagerName" $w) "key" .name))) -}}
  {{- end -}}
{{- end -}}
{{- if $env -}}
{{- toYaml $env -}}
{{- end -}}
{{- end -}}

{{/*
Prints the readiness probe of a service.
Argument: a service entry. Prints nothing when there is no probe.
*/}}
{{- define "application.readinessProbe" -}}
{{- $hc := .healthcheck | default dict -}}
{{- $port := 0 -}}
{{- if hasKey $hc "port" -}}
  {{- $port = int $hc.port -}}
{{- else if .ingress -}}
  {{- $port = int .ingress.port -}}
{{- end -}}
{{- if $port -}}
{{- $path := $hc.path | default "/readyz" -}}
{{- toYaml (dict "httpGet" (dict "path" $path "port" $port)) -}}
{{- end -}}
{{- end -}}

{{/*
Prints the container named "main".
Argument: dict "workload" <entry> "kind" "service"|"job"
Only kind "service" gets the readiness probe.
*/}}
{{- define "application.container" -}}
{{- if not (has .kind (list "service" "job")) -}}{{- fail (printf "unknown workload kind %q" .kind) -}}{{- end -}}
{{- $w := .workload -}}
{{- $c := dict "name" "main" "image" (printf "%s:%s" $w.image.repository $w.image.tag) -}}
{{- if $w.command -}}{{- $_ := set $c "command" $w.command -}}{{- end -}}
{{- if $w.args -}}{{- $_ := set $c "args" $w.args -}}{{- end -}}
{{- $env := include "application.env" $w -}}
{{- if $env -}}{{- $_ := set $c "env" (fromYamlArray $env) -}}{{- end -}}
{{- $_ := set $c "resources" (dict "requests" (dict "cpu" $w.resources.cpu "memory" $w.resources.memory) "limits" (dict "memory" $w.resources.memory)) -}}
{{- if eq .kind "service" -}}
  {{- $probe := include "application.readinessProbe" $w -}}
  {{- if $probe -}}{{- $_ := set $c "readinessProbe" (fromYaml $probe) -}}{{- end -}}
{{- end -}}
{{- toYaml $c -}}
{{- end -}}

{{/*
Prints the pod spec. Kind "job" adds restartPolicy: OnFailure.
Argument: dict "workload" <entry> "kind" "service"|"job"
*/}}
{{- define "application.podSpec" -}}
{{- if not (has .kind (list "service" "job")) -}}{{- fail (printf "unknown workload kind %q" .kind) -}}{{- end -}}
{{- $w := .workload -}}
{{- $s := dict "serviceAccountName" $w.name "containers" (list (fromYaml (include "application.container" .))) -}}
{{- if eq .kind "job" -}}{{- $_ := set $s "restartPolicy" "OnFailure" -}}{{- end -}}
{{- toYaml $s -}}
{{- end -}}

{{/*
Prints the pod template: labels, the default-container annotation and the pod spec.
Argument: dict "workload" <entry> "kind" "service"|"job" "root" $
*/}}
{{- define "application.podTemplate" -}}
metadata:
  labels:
    {{- include "application.labels" (dict "name" .workload.name "root" .root) | nindent 4 }}
  annotations:
    kubectl.kubernetes.io/default-container: main
spec:
  {{- include "application.podSpec" . | nindent 2 }}
{{- end -}}

{{/*
Prints the path and the pathType of a public ingress.
Argument: the ingress.public map
*/}}
{{- define "application.ingressPath" -}}
{{- $p := .path | default dict -}}
{{- if hasKey $p "literal" -}}
path: {{ $p.literal | quote }}
pathType: Exact
{{- else if hasKey $p "prefix" -}}
path: {{ $p.prefix | quote }}
pathType: Prefix
{{- else -}}
path: "/"
pathType: Prefix
{{- end -}}
{{- end -}}

{{/*
Prints the job spec. Always prints backoffLimit, 0 when maxRetries is absent.
Argument: dict "workload" <entry> "root" $
*/}}
{{- define "application.jobSpec" -}}
backoffLimit: {{ .workload.maxRetries | default 0 | int }}
template:
  {{- include "application.podTemplate" (dict "workload" .workload "kind" "job" "root" .root) | nindent 2 }}
{{- end -}}

{{/*
Checks names. A name must be unique across services,
initJobs and cronJobs, and across generatedSecrets. Prints nothing.
Argument: $
*/}}
{{- define "application.validateNames" -}}
{{- $seen := dict -}}
{{- range (concat (.Values.services | default list) (.Values.initJobs | default list) (.Values.cronJobs | default list)) -}}
  {{- if hasKey $seen .name -}}{{- fail (printf "duplicate workload name %q" .name) -}}{{- end -}}
  {{- $_ := set $seen .name true -}}
{{- end -}}
{{- $secrets := dict -}}
{{- range .Values.generatedSecrets | default list -}}
  {{- if hasKey $secrets .name -}}{{- fail (printf "duplicate generated secret name %q" .name) -}}{{- end -}}
  {{- $_ := set $secrets .name true -}}
{{- end -}}
{{- range (concat (.Values.services | default list) (.Values.initJobs | default list) (.Values.cronJobs | default list)) -}}
  {{- $w := . -}}
  {{- range .env | default list -}}
    {{- if and (hasKey . "fromAWSSecretsManager") (hasKey $secrets (include "application.awsSecretsManagerName" $w)) -}}
      {{- fail (printf "generated secret name %q equals the AWS Secrets Manager secret of workload %q" (include "application.awsSecretsManagerName" $w) $w.name) -}}
    {{- end -}}
  {{- end -}}
{{- end -}}
{{- end -}}
