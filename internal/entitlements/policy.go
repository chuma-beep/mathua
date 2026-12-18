package entitlements

// ResourceLimits are the fair-use ceilings for expensive operations. They are
// separate from capabilities: a capability says whether a learner may use a
// feature, while a limit says how much of a metered resource that feature may
// consume in a period. Core learning has no plan quota.
type ResourceLimits struct {
	AIRequestsDaily   int64
	AIRequestsMonthly int64
	AITokensDaily     int64

	CourseUploadsDaily       int64
	CourseExtractionsMonthly int64
	CourseAIMapsDaily        int64
	CourseAIMapsMonthly      int64

	ExportsDaily int64
}

// DefaultResourceLimits returns the built-in policy for a plan. The server may
// override any field from environment configuration; this function is the
// single default table so tests and docs read the same numbers.
func DefaultResourceLimits(plan Plan) ResourceLimits {
	if ParsePlan(string(plan)) == PlanPremium {
		return ResourceLimits{
			AIRequestsDaily:          50,
			AIRequestsMonthly:        1000,
			AITokensDaily:            200000,
			CourseUploadsDaily:       20,
			CourseExtractionsMonthly: 100,
			CourseAIMapsDaily:        20,
			CourseAIMapsMonthly:      100,
			ExportsDaily:             20,
		}
	}
	return ResourceLimits{
		AIRequestsDaily:          5,
		AIRequestsMonthly:        100,
		AITokensDaily:            20000,
		CourseUploadsDaily:       0,
		CourseExtractionsMonthly: 0,
		CourseAIMapsDaily:        0,
		CourseAIMapsMonthly:      0,
		ExportsDaily:             0,
	}
}

// ResourceLimitsFor resolves limits for an already-resolved entitlement. A
// missing or Free entitlement gets the Free table; a premium grant of any
// source (subscription, trial, contributor, owner, admin) gets Plus limits.
func ResourceLimitsFor(ent Entitlement) ResourceLimits {
	if ent.Premium {
		return DefaultResourceLimits(PlanPremium)
	}
	return DefaultResourceLimits(PlanFree)
}
