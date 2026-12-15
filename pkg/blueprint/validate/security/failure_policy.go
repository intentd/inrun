package security

import "fmt"

// failurePolicy is one declared failurePolicy and the field it came from.
type failurePolicy struct{ field, value string }

// validateFailurePolicies checks that every failurePolicy is a value the API
// server takes, spelled as Kubernetes spells it: any other value would
// register the webhook with Ignore, silently letting requests through while
// Inrun is unreachable.
func (c *checker) validateFailurePolicies() error {
	sec := c.Blueprint.Security
	var policies []failurePolicy
	if sec.Webhooks != nil {
		policies = append(policies, failurePolicy{"security.webhooks.failurePolicy", sec.Webhooks.FailurePolicy})
	}
	if sec.DeletionProtection != nil {
		policies = append(policies, failurePolicy{"security.deletionProtection.failurePolicy", sec.DeletionProtection.FailurePolicy})
	}
	if sec.NamespaceProtection != nil {
		policies = append(policies, failurePolicy{"security.namespaceProtection.failurePolicy", sec.NamespaceProtection.FailurePolicy})
	}
	for _, p := range policies {
		switch p.value {
		case "", "Fail", "Ignore":
		default:
			return fmt.Errorf("%s: %q is not a failure policy; use Fail or Ignore", p.field, p.value)
		}
	}
	return nil
}
