{{/*
Name of the capi-node snapshot. The value image.buildTime selects the build.
*/}}
{{- define "hetzner-cluster.imageName" -}}
{{- printf "capi-node-%s-%s" (trimPrefix "v" .Values.kubernetes.version) (required "image.buildTime is required" .Values.image.buildTime) -}}
{{- end -}}
