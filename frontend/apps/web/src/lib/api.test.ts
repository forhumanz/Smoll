import { afterEach, describe, expect, it, vi } from "vitest";
import {
	API_BASE_URL,
	ApiError,
	fetchStats,
	parseDecision,
	requestDecision,
	sendFeedback,
} from "./api";

const decision = {
	decision_id: "d-1",
	candidate_actions: ["a", "b", "c", "d", "e"],
	presented_actions: [
		{ id: "a", title: "Action A", description: "Do A." },
		{ id: "b", title: "Action B", description: "Do B." },
	],
	reason: "Because.",
	trace: {
		context_key: "office|afternoon|medium",
		llm_used: false,
		fallback_reason: "llm_disabled",
		candidate_ids: ["a", "b", "c", "d", "e"],
		validated_ids: ["a", "b", "c", "d", "e"],
		beta_before: {},
		selected_ids: ["a", "b"],
	},
};

function mockFetch(status: number, body: unknown) {
	const fetchMock = vi.fn(async () => Response.json(body, { status }));
	vi.stubGlobal("fetch", fetchMock);
	return fetchMock;
}

afterEach(() => {
	vi.unstubAllGlobals();
});

describe("API base URL", () => {
	it("defaults to the local backend", () => {
		expect(API_BASE_URL).toBe("http://localhost:8080");
	});
});

describe("requestDecision", () => {
	it("posts the request as JSON and returns the decision", async () => {
		const fetchMock = mockFetch(200, decision);
		const request = {
			user_id: "demo-alex",
			persona_id: "calm",
			context: { location: "office" },
		};

		const got = await requestDecision(request);

		expect(got.decision_id).toBe("d-1");
		const [url, init] = fetchMock.mock.calls[0] as unknown as [
			string,
			RequestInit,
		];
		expect(url).toBe(`${API_BASE_URL}/api/decision`);
		expect(init.method).toBe("POST");
		expect(JSON.parse(String(init.body))).toEqual(request);
	});

	it("turns an API error payload into an ApiError", async () => {
		mockFetch(400, { code: "invalid_request", message: "bad persona" });

		await expect(
			requestDecision({ user_id: "u", context: {} }),
		).rejects.toMatchObject({
			code: "invalid_request",
			message: "bad persona",
		});
	});

	it("reports an unreachable API", async () => {
		vi.stubGlobal(
			"fetch",
			vi.fn(async () => {
				throw new TypeError("Failed to fetch");
			}),
		);

		await expect(
			requestDecision({ user_id: "u", context: {} }),
		).rejects.toMatchObject({ code: "network_error" });
	});

	it("rejects a response that does not match the contract", async () => {
		mockFetch(200, {
			...decision,
			presented_actions: [decision.presented_actions[0]],
		});

		await expect(
			requestDecision({ user_id: "u", context: {} }),
		).rejects.toMatchObject({ code: "invalid_response" });
	});
});

describe("parseDecision", () => {
	it("keeps the llm_used and fallback_reason of the trace", () => {
		const got = parseDecision(decision);

		expect(got.trace.llm_used).toBe(false);
		expect(got.trace.fallback_reason).toBe("llm_disabled");
	});

	it("rejects a payload without trace", () => {
		expect(() => parseDecision({ decision_id: "d" })).toThrow(ApiError);
	});
});

describe("sendFeedback", () => {
	it("posts the feedback for the decision", async () => {
		const fetchMock = mockFetch(200, {
			decision_id: "d-1",
			feedback: { response: "completed" },
		});

		await sendFeedback({
			decision_id: "d-1",
			response: "completed",
			selected_action_id: "a",
		});

		const [url, init] = fetchMock.mock.calls[0] as unknown as [
			string,
			RequestInit,
		];
		expect(url).toBe(`${API_BASE_URL}/api/feedback`);
		expect(JSON.parse(String(init.body))).toEqual({
			decision_id: "d-1",
			response: "completed",
			selected_action_id: "a",
		});
	});

	it("surfaces a refused feedback", async () => {
		mockFetch(400, { code: "invalid_request", message: "already recorded" });

		await expect(
			sendFeedback({ decision_id: "d-1", response: "declined" }),
		).rejects.toMatchObject({ message: "already recorded" });
	});
});

describe("fetchStats", () => {
	it("reads the Beta parameters of the user", async () => {
		const fetchMock = mockFetch(200, {
			user_id: "demo alex",
			params: [{ context_key: "k", action_id: "a", alpha: 2, beta: 1 }],
		});

		const got = await fetchStats("demo alex");

		expect(got).toEqual([
			{ context_key: "k", action_id: "a", alpha: 2, beta: 1 },
		]);
		expect((fetchMock.mock.calls[0] as unknown as [string])[0]).toBe(
			`${API_BASE_URL}/api/stats?user_id=demo%20alex`,
		);
	});
});
