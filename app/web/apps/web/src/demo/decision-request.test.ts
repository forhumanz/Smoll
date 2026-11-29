import { describe, expect, it } from "vitest";
import { buildDecisionRequest, DEMO_USER_ID } from "./decision-request";

describe("buildDecisionRequest", () => {
	it("derives the request from the context, persona and inactivity controls", () => {
		expect(buildDecisionRequest("office", "calm", 120)).toEqual({
			user_id: DEMO_USER_ID,
			persona_id: "calm",
			context: {
				location: "office",
				time_of_day: "afternoon",
				sedentary_minutes: 120,
			},
		});
	});

	it("maps each demo context to its own location and time of day", () => {
		const home = buildDecisionRequest("home", "intense", 60).context;
		const family = buildDecisionRequest("family", "social", 180).context;

		expect(home).toMatchObject({ location: "home", time_of_day: "afternoon" });
		expect(family).toMatchObject({ location: "other", time_of_day: "evening" });
	});

	it("does not invent signals the demo does not have", () => {
		const { context } = buildDecisionRequest("office", "intense", 90);

		expect(Object.keys(context).sort()).toEqual([
			"location",
			"sedentary_minutes",
			"time_of_day",
		]);
	});
});
