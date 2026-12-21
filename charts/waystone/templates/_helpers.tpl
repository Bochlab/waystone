{{- define "waystone.selector" -}}
app.kubernetes.io/name: waystone
app.kubernetes.io/instance: {{ .Release.Name | quote }}
{{- end -}}

{{- define "waystone.labels" -}}
{{ include "waystone.selector" . }}
app.kubernetes.io/managed-by: {{ .Release.Service | quote }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | quote }}
{{- end -}}
