# Design principle: production must not rely on a Single-AZ SLA commitment.
#
# Input (one document): env, service, facts[chapter][fact] = {value, known},
# declared, chapters. Add a message to deny for each violation.
# Human-owned: agents are not allowed to edit this file.
package tfdoc.rules

deny contains msg if {
	input.env == "prod"
	some name, fact in input.facts.sla
	startswith(name, "commitment")
	fact.known
	contains(fact.value, "Single-AZ")
	msg := sprintf("%s/%s: production relies on the %q SLA commitment; deploy across multiple AZs or record an ADR", [input.env, input.service, fact.value])
}
