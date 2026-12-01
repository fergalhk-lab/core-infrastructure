# Turns the deployer output into the output that the chart should give.
# It takes the array of objects and returns the array.
# The wiki page docs/agents/components/application-chart.md lists each difference.

# Difference 1: the chart renders no Namespace.
map(select(.kind != "Namespace"))

# Difference 2: managed-by is Helm, at any depth. The pod template has the label too.
| walk(
    if type == "object" and has("app.kubernetes.io/managed-by")
    then .["app.kubernetes.io/managed-by"] = "Helm"
    else . end
  )

# The Go marshaller writes an empty status. The chart does not.
| map(del(.status))

# The Go marshaller writes noUpper: false on the Password. The chart does not.
| map(if .spec.noUpper == false then del(.spec.noUpper) else . end)
