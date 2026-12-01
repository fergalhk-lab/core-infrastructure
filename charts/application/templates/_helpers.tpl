{{/*
Replaces BuildLabels in labels.go.
Argument: dict "name" <string> "root" $
*/}}
{{- define "application.labels" -}}
app.kubernetes.io/name: {{ .name | quote }}
app.kubernetes.io/part-of: {{ .root.Values.name | quote }}
app.kubernetes.io/managed-by: Helm
{{- end -}}

{{/*
Replaces the inline selector map in GenerateDeployment and GenerateService.
Argument: dict "name" <string>
*/}}
{{- define "application.selectorLabels" -}}
app.kubernetes.io/name: {{ .name | quote }}
{{- end -}}

{{/*
Replaces the ObjectMeta literal in each Generate function.
Argument: dict "name" <string> "root" $
*/}}
{{- define "application.metadata" -}}
name: {{ .name | quote }}
namespace: {{ .root.Release.Namespace | quote }}
labels:
  {{- include "application.labels" . | nindent 2 }}
{{- end -}}

{{/*
Replaces the env loop in BuildContainer.
Argument: a workload entry. Prints nothing when the list is empty.
*/}}
{{- define "application.env" -}}
{{- $env := list -}}
{{- range .env | default list -}}
  {{- if hasKey . "rawValue" -}}
    {{- $e := dict "name" .name -}}
    {{- if ne (toString .rawValue) "" -}}
      {{- $_ := set $e "value" (toString .rawValue) -}}
    {{- end -}}
    {{- $env = append $env $e -}}
  {{- else if hasKey . "fromGeneratedSecret" -}}
    {{- $env = append $env (dict "name" .name "valueFrom" (dict "secretKeyRef" (dict "name" .fromGeneratedSecret "key" "password"))) -}}
  {{- end -}}
{{- end -}}
{{- if .iamRoleARN -}}
  {{- $env = append $env (dict "name" "AWS_ROLE_ARN" "value" .iamRoleARN) -}}
  {{- $env = append $env (dict "name" "AWS_WEB_IDENTITY_TOKEN_FILE" "value" "/var/run/secrets/eks.amazonaws.com/serviceaccount/token") -}}
{{- end -}}
{{- if $env -}}
{{- toYaml $env -}}
{{- end -}}
{{- end -}}

{{/*
Replaces buildReadinessProbe in deployment.go.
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
Replaces BuildContainer in podspec.go.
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
{{- if $w.iamRoleARN -}}
  {{- $_ := set $c "volumeMounts" (list (dict "name" "aws-iam-token" "mountPath" "/var/run/secrets/eks.amazonaws.com/serviceaccount" "readOnly" true)) -}}
{{- end -}}
{{- toYaml $c -}}
{{- end -}}

{{/*
Replaces BuildPodSpec in podspec.go. Kind "job" adds restartPolicy: OnFailure,
which buildJobSpec sets in deployer.
Argument: dict "workload" <entry> "kind" "service"|"job"
*/}}
{{- define "application.podSpec" -}}
{{- if not (has .kind (list "service" "job")) -}}{{- fail (printf "unknown workload kind %q" .kind) -}}{{- end -}}
{{- $w := .workload -}}
{{- $s := dict "serviceAccountName" $w.name "containers" (list (fromYaml (include "application.container" .))) -}}
{{- if eq .kind "job" -}}{{- $_ := set $s "restartPolicy" "OnFailure" -}}{{- end -}}
{{- if $w.iamRoleARN -}}
  {{- $_ := set $s "volumes" (list (dict "name" "aws-iam-token" "projected" (dict "sources" (list (dict "serviceAccountToken" (dict "audience" "sts.amazonaws.com" "expirationSeconds" 86400 "path" "token")))))) -}}
{{- end -}}
{{- toYaml $s -}}
{{- end -}}

{{/*
Replaces the pod template literal in GenerateDeployment and buildJobSpec.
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
Replaces ingressPath in ingress.go.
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
Replaces buildJobSpec in job.go. Always prints backoffLimit, 0 when maxRetries is absent.
Argument: dict "workload" <entry> "root" $
*/}}
{{- define "application.jobSpec" -}}
backoffLimit: {{ .workload.maxRetries | default 0 | int }}
template:
  {{- include "application.podTemplate" (dict "workload" .workload "kind" "job" "root" .root) | nindent 2 }}
{{- end -}}

{{/*
Implements deliberate difference 6: a name must be unique across services,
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
{{- end -}}
