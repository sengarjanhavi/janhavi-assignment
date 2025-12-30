package challenge_registry

// IsChallengeEnabledForTenant checks if a challenge is enabled for a tenant.
// This is a mock implementation - in production this would check a real feature flag system.
func IsChallengeEnabledForTenant(challengeID string, tenantFlags map[string]bool) bool {
	if tenantFlags == nil {
		return true // default: all enabled
	}
	enabled, exists := tenantFlags[challengeID]
	if !exists {
		return true // not specified = enabled
	}
	return enabled
}
