// Client of the Smoll Go API (docs/api-contract.md). It holds no secret: the LLM
// key stays on the backend.

const DEFAULT_API_URL = "http://localhost:8080";
const REQUEST_TIMEOUT_MS = 15_000;

// The API base URL comes from VITE_API_URL (see apps/web/.env.example); without
// it the local backend is used.
export const API_BASE_URL = String(
	import.meta.env.VITE_API_URL || DEFAULT_API_URL,
).replace(/\/+$/, "");

export type PresentedAction = {
	id: string;
	title: string;
	description: string;
};

export type BetaParams = { alpha: number; beta: number };

export type DecisionContext = {
	location?: string;
	time_of_day?: string;
	sedentary_minutes?: number;
};

export type DecisionRequest = {
	user_id: string;
	persona_id?: string;
	context: DecisionContext;
};

// What the trace says about the shortlist. llm_used is true only when the five
// candidates are exactly the validated IDs returned by the LLM.
export type DecisionTrace = {
	context_key: string;
	llm_used: boolean;
	fallback_reason?: string;
	candidate_ids: string[];
	validated_ids: string[];
	llm_validated_ids?: string[];
	fallback_filled_ids?: string[];
	rejected_ids?: string[];
	recent_action_ids?: string[];
	beta_before: Record<string, BetaParams>;
	samples?: Record<string, number>;
	selected_ids: string[];
};

export type DecisionResponse = {
	decision_id: string;
	candidate_actions: string[];
	presented_actions: [PresentedAction, PresentedAction];
	reason: string;
	trace: DecisionTrace;
};

export type FeedbackKind = "completed" | "selected" | "declined" | "expired";

export type FeedbackRequest = {
	decision_id: string;
	response: FeedbackKind;
	selected_action_id?: string;
};

export type ActionStats = {
	context_key: string;
	action_id: string;
	alpha: number;
	beta: number;
};

// ApiError is every failure of a call: the network, a timeout, an error payload
// of the API, or a response that does not match the contract.
export class ApiError extends Error {
	readonly code: string;

	constructor(code: string, message: string) {
		super(message);
		this.name = "ApiError";
		this.code = code;
	}
}

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === "object" && value !== null && !Array.isArray(value);
}

function isStringArray(value: unknown): value is string[] {
	return Array.isArray(value) && value.every((v) => typeof v === "string");
}

function isPresentedAction(value: unknown): value is PresentedAction {
	return (
		isRecord(value) &&
		typeof value.id === "string" &&
		typeof value.title === "string" &&
		typeof value.description === "string"
	);
}

function invalidResponse(what: string): ApiError {
	return new ApiError(
		"invalid_response",
		`The API answer for ${what} does not match the contract.`,
	);
}

// Checks the parts of a decision the interface relies on.
export function parseDecision(data: unknown): DecisionResponse {
	if (!isRecord(data) || !isRecord(data.trace))
		throw invalidResponse("decision");
	const { trace } = data;
	const presented = data.presented_actions;
	if (
		typeof data.decision_id !== "string" ||
		typeof data.reason !== "string" ||
		!isStringArray(data.candidate_actions) ||
		!Array.isArray(presented) ||
		presented.length !== 2 ||
		!presented.every(isPresentedAction) ||
		typeof trace.context_key !== "string" ||
		typeof trace.llm_used !== "boolean" ||
		!isStringArray(trace.candidate_ids)
	) {
		throw invalidResponse("decision");
	}
	return data as DecisionResponse;
}

function parseStats(data: unknown): ActionStats[] {
	if (!isRecord(data) || !Array.isArray(data.params)) {
		throw invalidResponse("stats");
	}
	for (const p of data.params) {
		if (
			!isRecord(p) ||
			typeof p.context_key !== "string" ||
			typeof p.action_id !== "string" ||
			typeof p.alpha !== "number" ||
			typeof p.beta !== "number"
		) {
			throw invalidResponse("stats");
		}
	}
	return data.params as ActionStats[];
}

async function call(path: string, init?: RequestInit): Promise<unknown> {
	let response: Response;
	try {
		response = await fetch(`${API_BASE_URL}${path}`, {
			...init,
			signal: AbortSignal.timeout(REQUEST_TIMEOUT_MS),
		});
	} catch (error) {
		if (error instanceof DOMException && error.name === "TimeoutError") {
			throw new ApiError("timeout", "The Smoll API took too long to answer.");
		}
		throw new ApiError(
			"network_error",
			`Cannot reach the Smoll API at ${API_BASE_URL}.`,
		);
	}

	let body: unknown;
	try {
		body = await response.json();
	} catch {
		body = undefined;
	}
	if (!response.ok) {
		if (
			isRecord(body) &&
			typeof body.code === "string" &&
			typeof body.message === "string"
		) {
			throw new ApiError(body.code, body.message);
		}
		throw new ApiError("http_error", `The API answered ${response.status}.`);
	}
	return body;
}

function postJson(path: string, payload: unknown): Promise<unknown> {
	return call(path, {
		method: "POST",
		headers: { "Content-Type": "application/json" },
		body: JSON.stringify(payload),
	});
}

// POST /api/decision.
export async function requestDecision(
	request: DecisionRequest,
): Promise<DecisionResponse> {
	return parseDecision(await postJson("/api/decision", request));
}

// POST /api/feedback.
export async function sendFeedback(request: FeedbackRequest): Promise<void> {
	const ack = await postJson("/api/feedback", request);
	if (!isRecord(ack) || ack.decision_id !== request.decision_id) {
		throw invalidResponse("feedback");
	}
}

// GET /api/stats?user_id=...: the Beta parameters of every (context, action).
export async function fetchStats(userId: string): Promise<ActionStats[]> {
	return parseStats(
		await call(`/api/stats?user_id=${encodeURIComponent(userId)}`),
	);
}
