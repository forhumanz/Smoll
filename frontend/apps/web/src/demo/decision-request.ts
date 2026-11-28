import type { DecisionRequest } from "#/lib/api";

// The demo user whose history and Beta parameters the API keeps.
export const DEMO_USER_ID = "demo-alex";

// What each demo context says about the situation, in the API vocabulary
// (docs/api-contract.md). time_of_day follows the clock shown on the phone for
// that context. Every other signal is left out, so the API reads it as unknown.
const CONTEXT_SIGNALS = {
	office: { location: "office", time_of_day: "afternoon" },
	home: { location: "home", time_of_day: "afternoon" },
	family: { location: "other", time_of_day: "evening" },
} as const;

export type DemoContextId = keyof typeof CONTEXT_SIGNALS;

// Builds the POST /api/decision body from the demo controls.
export function buildDecisionRequest(
	contextId: DemoContextId,
	personaId: string,
	inactivityMinutes: number,
): DecisionRequest {
	return {
		user_id: DEMO_USER_ID,
		persona_id: personaId,
		context: {
			...CONTEXT_SIGNALS[contextId],
			sedentary_minutes: inactivityMinutes,
		},
	};
}
