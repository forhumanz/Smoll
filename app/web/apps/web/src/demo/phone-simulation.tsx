import {
	type CSSProperties,
	type ReactNode,
	useEffect,
	useRef,
	useState,
} from "react";
import {
	ApiError,
	type DecisionResponse,
	fetchStats,
	requestDecision,
	sendFeedback,
} from "#/lib/api";
import { buildDecisionRequest, DEMO_USER_ID } from "./decision-request";

type Nudge = {
	id: string;
	context: string;
	tone: string;
	title: string;
	time: string;
	body: string;
	actions: [string, string];
};

type CardItem = { nudge: Nudge; key: number };

const CONTEXTS = [
	{
		id: "office",
		label: "Office",
		detail:
			"Monday, 2:30 pm. You are at the office, sitting since this morning.",
		time: "14:30",
		date: "Monday 23 November",
	},
	{
		id: "home",
		label: "Home",
		detail:
			"Saturday, 5 pm. You are on the couch at home, with nothing planned.",
		time: "17:00",
		date: "Saturday 28 November",
	},
	{
		id: "family",
		label: "Family",
		detail: "Friday evening. Family dinner, sitting at the table for a while.",
		time: "20:15",
		date: "Friday 27 November",
	},
] as const;

type ContextId = (typeof CONTEXTS)[number]["id"];

const PERSONAS = [
	{
		id: "intense",
		label: "Intense",
		detail:
			"You like short, intense activities. A sharp burst, then you are done.",
	},
	{
		id: "calm",
		label: "Calm",
		detail:
			"You prefer a calmer activity, and you do not like doing it in front of people.",
	},
	{
		id: "social",
		label: "Social",
		detail:
			"You prefer activities that can be social, shared with other people.",
	},
] as const;

type PersonaId = (typeof PERSONAS)[number]["id"];

const INACTIVITY_STOPS = [60, 90, 120, 180] as const;

// The notification of a decision: a question naming the two presented actions,
// which are also its buttons. The model's own explanation (decision.reason) is
// not shown: it is written for the trace, not for the user.
function nudgeFromDecision(decision: DecisionResponse, minutes: number): Nudge {
	const [first, second] = decision.presented_actions;
	return {
		id: decision.decision_id,
		context: `${minutes} min sitting`,
		tone: "#2aa79c",
		title: "Smoll",
		time: "now",
		body: `Time to move a little: ${first.title} or ${second.title}?`,
		actions: [first.title, second.title],
	};
}

function errorMessage(error: unknown): string {
	return error instanceof ApiError
		? error.message
		: "Something went wrong. Try again.";
}

// One line telling where the five candidates came from (trace.llm_used and
// trace.fallback_reason), so a fallback is never mistaken for the LLM.
function shortlistSource(trace: DecisionResponse["trace"]): string {
	const source = trace.llm_used
		? "LLM shortlist"
		: `Fallback shortlist (${trace.fallback_reason ?? "no reason given"})`;
	return `${source} · ${trace.context_key}`;
}

const glyph = (
	<svg
		aria-hidden="true"
		width="19"
		height="19"
		viewBox="0 0 24 24"
		fill="none"
		stroke="currentColor"
		strokeWidth="2"
		strokeLinecap="round"
		strokeLinejoin="round"
	>
		<path d="M13 4a2 2 0 1 0 0 4 2 2 0 0 0 0-4Z" />
		<path d="m11 9-2 4 3 2 1 5M9 13l-3 2M14 10l3 2 1 4" />
	</svg>
);

const appDefs: { label: string; color: string; glyph: ReactNode }[] = [
	{
		label: "Messages",
		color: "#367940",
		glyph: (
			<svg
				aria-hidden="true"
				width="24"
				height="24"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				strokeWidth="2"
				strokeLinejoin="round"
			>
				<path d="M20 15a3 3 0 0 1-3 3H8l-4 3V6a3 3 0 0 1 3-3h10a3 3 0 0 1 3 3z" />
			</svg>
		),
	},
	{
		label: "Music",
		color: "#ff2365",
		glyph: (
			<svg
				aria-hidden="true"
				width="24"
				height="24"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				strokeWidth="2"
				strokeLinecap="round"
			>
				<path d="M9 18V5l10-2v13" />
				<circle cx="6" cy="18" r="3" />
				<circle cx="16" cy="16" r="3" />
			</svg>
		),
	},
	{
		label: "Health",
		color: "#ed4e4e",
		glyph: (
			<svg
				aria-hidden="true"
				width="24"
				height="24"
				viewBox="0 0 24 24"
				fill="currentColor"
			>
				<path d="M12 21s-8-5.1-8-10.4A4.6 4.6 0 0 1 12 7a4.6 4.6 0 0 1 8 3.6C20 15.9 12 21 12 21Z" />
			</svg>
		),
	},
	{
		label: "Weather",
		color: "#0a70ff",
		glyph: (
			<svg
				aria-hidden="true"
				width="24"
				height="24"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				strokeWidth="2"
				strokeLinecap="round"
			>
				<circle cx="12" cy="12" r="4" />
				<path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2" />
			</svg>
		),
	},
	{
		label: "Calendar",
		color: "#5c59f3",
		glyph: (
			<svg
				aria-hidden="true"
				width="24"
				height="24"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				strokeWidth="2"
			>
				<rect x="3" y="5" width="18" height="16" rx="3" />
				<path d="M8 3v4M16 3v4M3 10h18" />
			</svg>
		),
	},
	{
		label: "Coffee",
		color: "#ff9359",
		glyph: (
			<svg
				aria-hidden="true"
				width="24"
				height="24"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				strokeWidth="2"
				strokeLinecap="round"
			>
				<path d="M4 9h13v6a5 5 0 0 1-5 5H9a5 5 0 0 1-5-5zM17 10h2a3 3 0 0 1 0 6h-2M8 5v2M12 5v2" />
			</svg>
		),
	},
	{
		label: "Photos",
		color: "#8c99fa",
		glyph: (
			<svg
				aria-hidden="true"
				width="24"
				height="24"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				strokeWidth="2"
			>
				<rect x="3" y="4" width="18" height="16" rx="3" />
				<circle cx="9" cy="10" r="2" />
				<path d="m4 18 5-5 4 4 3-3 4 4" />
			</svg>
		),
	},
	{ label: "Smoll", color: "#2aa79c", glyph },
	{
		label: "Phone",
		color: "#7fca6c",
		glyph: (
			<svg
				aria-hidden="true"
				width="24"
				height="24"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				strokeWidth="2"
			>
				<path d="M6 3h4l2 5-2.5 1.5a15 15 0 0 0 5 5L16 12l5 2v4a2 2 0 0 1-2 2A16 16 0 0 1 4 5a2 2 0 0 1 2-2Z" />
			</svg>
		),
	},
	{
		label: "Safari",
		color: "#579dff",
		glyph: (
			<svg
				aria-hidden="true"
				width="24"
				height="24"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				strokeWidth="2"
			>
				<circle cx="12" cy="12" r="9" />
				<path d="m15 9-2 5-5 2 2-5z" />
			</svg>
		),
	},
	{
		label: "Notes",
		color: "#ffb619",
		glyph: (
			<svg
				aria-hidden="true"
				width="24"
				height="24"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				strokeWidth="2"
			>
				<path d="M5 3h14v18H5zM8 8h8M8 12h8M8 16h5" />
			</svg>
		),
	},
	{
		label: "Settings",
		color: "#6c6f85",
		glyph: (
			<svg
				aria-hidden="true"
				width="24"
				height="24"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				strokeWidth="2"
			>
				<circle cx="12" cy="12" r="3" />
				<path d="M12 2v3M12 19v3M2 12h3M19 12h3M5 5l2 2M17 17l2 2M19 5l-2 2M7 17l-2 2" />
			</svg>
		),
	},
];

// One notification, with its two possible actions.
function NotificationCard({
	item,
	busy,
	onAction,
}: {
	item: CardItem;
	busy: boolean;
	onAction: (index: 0 | 1) => void;
}) {
	const { nudge } = item;
	return (
		<article className="notif-card">
			<div
				className="notif-card__icon"
				style={{ "--tone": nudge.tone } as CSSProperties}
			>
				{glyph}
			</div>
			<div className="notif-card__main">
				<div className="notif-card__head">
					<span className="notif-card__app">{nudge.title}</span>
					<span className="notif-card__time">{nudge.time}</span>
				</div>
				<p className="notif-card__body">{nudge.body}</p>
				<div className="notif-card__actions">
					<button
						type="button"
						className="cta-btn cta-btn--small"
						disabled={busy}
						onClick={() => onAction(0)}
					>
						{nudge.actions[0]}
					</button>
					<button
						type="button"
						className="cta-btn cta-btn--small cta-btn--secondary"
						disabled={busy}
						onClick={() => onAction(1)}
					>
						{nudge.actions[1]}
					</button>
				</div>
			</div>
		</article>
	);
}

// State shared by the phone and the small card holding its buttons.
export function usePhoneSimulation() {
	const [mode, setMode] = useState<"lock" | "home">("lock");
	const [cards, setCards] = useState<CardItem[]>([]);
	const [banner, setBanner] = useState<CardItem | null>(null);
	const [contextId, setContextId] = useState<ContextId>("office");
	const [personaId, setPersonaId] = useState<PersonaId>("intense");
	const [decision, setDecision] = useState<DecisionResponse | null>(null);
	const [busy, setBusy] = useState(false);
	const [error, setError] = useState<string | null>(null);
	const [result, setResult] = useState<string | null>(null);
	const [inactivityMinutes, setInactivityMinutes] =
		useState<(typeof INACTIVITY_STOPS)[number]>(60);

	const bannerTimer = useRef<number | null>(null);
	const keyCounter = useRef(0);
	// Identifies the latest request, so an answer that arrives after the controls
	// changed is ignored.
	const requestId = useRef(0);
	const modeRef = useRef<"lock" | "home">("lock");
	const phoneRef = useRef<HTMLDivElement>(null);
	const context = CONTEXTS.find((item) => item.id === contextId) ?? CONTEXTS[0];
	const clock = { time: context.time, date: context.date };

	useEffect(
		() => () => {
			if (bannerTimer.current !== null)
				window.clearTimeout(bannerTimer.current);
		},
		[],
	);

	const bump = () => {
		const el = phoneRef.current;
		if (!el) return;
		el.classList.remove("is-bumping");
		void el.offsetWidth;
		el.classList.add("is-bumping");
	};

	const switchMode = (next: "lock" | "home") => {
		modeRef.current = next;
		setMode(next);
	};

	const deliver = (nudge: Nudge) => {
		const item = { nudge, key: ++keyCounter.current };
		if (modeRef.current === "lock") {
			setCards((previous) => [item, ...previous].slice(0, 4));
		} else {
			setBanner(item);
			if (bannerTimer.current !== null)
				window.clearTimeout(bannerTimer.current);
			bannerTimer.current = window.setTimeout(() => setBanner(null), 6500);
		}
		bump();
	};

	const clearNotifications = () => {
		setCards([]);
		setBanner(null);
		if (bannerTimer.current !== null) window.clearTimeout(bannerTimer.current);
	};

	// Starts again from the controls: forgets the decision and what it showed.
	const resetScene = () => {
		requestId.current += 1;
		clearNotifications();
		setDecision(null);
		setBusy(false);
		setError(null);
		setResult(null);
	};

	const runInactivity = async () => {
		resetScene();
		const id = requestId.current;
		switchMode("lock");
		setBusy(true);
		try {
			const next = await requestDecision(
				buildDecisionRequest(contextId, personaId, inactivityMinutes),
			);
			if (id !== requestId.current) return;
			setDecision(next);
			deliver(nudgeFromDecision(next, inactivityMinutes));
		} catch (failure) {
			if (id !== requestId.current) return;
			setError(errorMessage(failure));
		} finally {
			if (id === requestId.current) setBusy(false);
		}
	};

	const setContext = (id: ContextId) => {
		setContextId(id);
		resetScene();
	};
	const setPersona = (id: PersonaId) => {
		setPersonaId(id);
		resetScene();
	};

	// Sends the user's answer to POST /api/feedback. An action button reports
	// that the action was done ("completed"); Decline names no action, so the API
	// records it without changing any parameter.
	const answer = async (response: "completed" | "declined", index?: 0 | 1) => {
		if (!decision) return;
		const action =
			index === undefined ? undefined : decision.presented_actions[index];
		const id = ++requestId.current;
		setBusy(true);
		setError(null);
		try {
			await sendFeedback({
				decision_id: decision.decision_id,
				response,
				selected_action_id: action?.id,
			});
		} catch (failure) {
			if (id === requestId.current) {
				setError(errorMessage(failure));
				setBusy(false);
			}
			return;
		}
		if (id !== requestId.current) return;

		clearNotifications();
		setDecision(null);
		if (!action || response === "declined") {
			setResult("Declined. No parameter changed: no action was named.");
			setBusy(false);
			return;
		}
		setResult(`Done: ${action.title}.`);
		try {
			const stats = await fetchStats(DEMO_USER_ID);
			if (id !== requestId.current) return;
			const entry = stats.find(
				(p) =>
					p.context_key === decision.trace.context_key &&
					p.action_id === action.id,
			);
			if (entry) {
				setResult(
					`Done: ${action.title}. Learned for ${entry.context_key}: alpha ${entry.alpha}, beta ${entry.beta}.`,
				);
			}
		} catch (failure) {
			if (id === requestId.current) {
				setError(
					`Answer recorded, but the stats failed: ${errorMessage(failure)}`,
				);
			}
		} finally {
			if (id === requestId.current) setBusy(false);
		}
	};

	return {
		mode,
		cards,
		banner,
		clock,
		contextId,
		personaId,
		decision,
		busy,
		error,
		result,
		inactivityMinutes,
		phoneRef,
		switchMode,
		setContext,
		setPersona,
		setInactivityMinutes,
		runInactivity,
		answer,
	};
}

type PhoneState = ReturnType<typeof usePhoneSimulation>;

// The standalone iPhone mockup: lock screen and home screen.
export function PhoneSimulation({ state }: { state: PhoneState }) {
	const { mode, cards, banner, clock, busy, phoneRef, answer } = state;

	return (
		<div className="phone-simulation">
			<div className="phone-scaler">
				<div className="phone-frame chrome-pwa frame-black" ref={phoneRef}>
					<div className="phone-btn phone-btn-action" />
					<div className="phone-btn phone-btn-volup" />
					<div className="phone-btn phone-btn-voldown" />
					<div className="phone-btn phone-btn-power" />
					<div className="phone-notch" />
					<div className="phone-viewport">
						<div className="status-bar-info">
							<div>
								<span>{clock.time}</span>
							</div>
							<div className="status-icons">
								<svg
									aria-hidden="true"
									width="19"
									height="13"
									viewBox="0 0 24 24"
									fill="currentColor"
								>
									<rect x="1" y="16" width="3.5" height="5" rx="0.5" />
									<rect x="6.5" y="12" width="3.5" height="9" rx="0.5" />
									<rect x="12" y="7.5" width="3.5" height="13.5" rx="0.5" />
									<rect
										className="battery-empty"
										x="17.5"
										y="3"
										width="3.5"
										height="18"
										rx="0.5"
									/>
								</svg>
								<svg
									aria-hidden="true"
									width="18"
									height="14"
									viewBox="0 0 24 24"
									fill="none"
									stroke="currentColor"
									strokeWidth="2.5"
									strokeLinecap="round"
									strokeLinejoin="round"
								>
									<path d="M12 20h.01" />
									<path d="M8.5 16.5a5 5 0 0 1 7 0" />
									<path d="M5 13a10 10 0 0 1 14 0" />
									<path d="M1.5 9.5a15 15 0 0 1 21 0" />
								</svg>
								<svg
									aria-hidden="true"
									width="25"
									height="13"
									viewBox="0 0 24 24"
									fill="none"
									stroke="currentColor"
									strokeWidth="2"
									strokeLinecap="round"
									strokeLinejoin="round"
								>
									<rect x="1" y="5" width="18" height="14" rx="3" />
									<line x1="22" y1="10" x2="22" y2="14" />
									<rect
										x="3"
										y="7"
										width="12"
										height="10"
										rx="1.5"
										fill="currentColor"
									/>
								</svg>
							</div>
						</div>
						<div className="home-indicator-area" />
						<div className="phone-screen">
							<div
								className="screen-layer lock-screen"
								hidden={mode !== "lock"}
							>
								<div className="wallpaper" />
								<div className="lock-content">
									<div className="lock-date">{clock.date}</div>
									<div className="lock-time">{clock.time}</div>
									<div className="notif-stack" aria-live="polite">
										{cards.map((item) => (
											<NotificationCard
												key={item.key}
												item={item}
												busy={busy}
												onAction={(index) => answer("completed", index)}
											/>
										))}
									</div>
								</div>
								<div className="lock-tools" aria-hidden="true">
									<span>
										<svg
											aria-hidden="true"
											width="17"
											height="17"
											viewBox="0 0 24 24"
											fill="none"
											stroke="currentColor"
											strokeWidth="2"
											strokeLinecap="round"
										>
											<path d="M12 2v2M5 5l1.5 1.5M2 12h2M20 12h2M17.5 6.5L19 5M8 21h8M9 17h6l1 4H8z" />
											<path d="M7 17a5 5 0 0 1 10 0" />
										</svg>
									</span>
									<span>
										<svg
											aria-hidden="true"
											width="17"
											height="17"
											viewBox="0 0 24 24"
											fill="none"
											stroke="currentColor"
											strokeWidth="2"
											strokeLinejoin="round"
										>
											<path d="M3 8h4l2-3h6l2 3h4v11H3z" />
											<circle cx="12" cy="13" r="4" />
										</svg>
									</span>
								</div>
							</div>

							<div className="screen-layer home-slide" hidden={mode !== "home"}>
								<div className="wallpaper wallpaper--home" />
								<div className="banner-slot" aria-live="polite">
									{banner && (
										<NotificationCard
											item={banner}
											busy={busy}
											onAction={(index) => answer("completed", index)}
										/>
									)}
								</div>
								<div className="app-grid">
									{appDefs.slice(0, 8).map((app) => (
										<div className="app" key={app.label}>
											<div
												className="app__icon"
												style={{ "--app-color": app.color } as CSSProperties}
											>
												{app.glyph}
											</div>
											<span className="app__label">{app.label}</span>
										</div>
									))}
								</div>
								<div className="page-dots" aria-hidden="true">
									<i />
									<i />
									<i />
								</div>
								<div className="dock">
									{appDefs.slice(8).map((app) => (
										<div className="app" key={app.label}>
											<div
												className="app__icon"
												style={{ "--app-color": app.color } as CSSProperties}
											>
												{app.glyph}
											</div>
										</div>
									))}
								</div>
							</div>
						</div>
					</div>
				</div>
			</div>
		</div>
	);
}

function SegmentedSwitch<T extends string>({
	legend,
	detail,
	options,
	value,
	onChange,
	className = "",
}: {
	legend: string;
	detail?: string;
	options: readonly { id: T; label: string }[];
	value: T;
	onChange: (id: T) => void;
	className?: string;
}) {
	const active = options.findIndex((item) => item.id === value);
	const columns = options.length;

	return (
		<fieldset className={className}>
			<legend className="sr-only">{legend}</legend>
			<div
				className="relative grid rounded-full bg-indigo-100/70 p-1"
				style={{ gridTemplateColumns: `repeat(${columns}, minmax(0, 1fr))` }}
			>
				<span
					aria-hidden="true"
					className="absolute inset-y-1 left-1 rounded-full bg-white shadow-soft transition duration-300 ease-smooth"
					style={{
						width: `calc((100% - 0.5rem) / ${columns})`,
						transform: `translateX(${Math.max(active, 0) * 100}%)`,
					}}
				/>
				{options.map((item) => {
					const selected = value === item.id;
					return (
						<button
							key={item.id}
							type="button"
							aria-pressed={selected}
							onClick={() => onChange(item.id)}
							className={`relative min-h-10 rounded-full px-1 text-sm font-medium transition-colors duration-300 pointer-coarse:min-h-11 ${
								selected ? "text-heading" : "text-paragraph hover:text-heading"
							}`}
						>
							{item.label}
						</button>
					);
				})}
			</div>
			{detail && (
				<p className="mt-8 px-1 text-base leading-6 text-caption">{detail}</p>
			)}
		</fieldset>
	);
}

// The card on the right: prepare the scene, then run it on the phone.
export function PhoneControls({ state }: { state: PhoneState }) {
	const {
		contextId,
		personaId,
		decision,
		busy,
		error,
		result,
		inactivityMinutes,
		setContext,
		setPersona,
		setInactivityMinutes,
		runInactivity,
		answer,
	} = state;
	const inactivityIndex = INACTIVITY_STOPS.indexOf(inactivityMinutes);
	const context = CONTEXTS.find((item) => item.id === contextId) ?? CONTEXTS[0];
	const persona = PERSONAS.find((item) => item.id === personaId) ?? PERSONAS[0];

	return (
		<div className="demo-card flex flex-col rounded-5xl bg-indigo-50 p-4 shadow-lift sm:p-5">
			<div className="grid min-h-0 flex-1 grid-rows-3 gap-4">
				<section
					aria-labelledby="context-panel-title"
					className="flex min-h-0 flex-col rounded-4xl bg-cream p-5 sm:p-6"
				>
					<h3
						id="context-panel-title"
						className="text-xl font-medium tracking-tight text-heading"
					>
						Context
					</h3>
					<SegmentedSwitch
						legend="Context"
						detail={context.detail}
						options={CONTEXTS}
						value={contextId}
						onChange={setContext}
						className="mt-5"
					/>
				</section>

				<section
					aria-labelledby="persona-panel-title"
					className="flex min-h-0 flex-col rounded-4xl bg-cream p-5 sm:p-6"
				>
					<h3
						id="persona-panel-title"
						className="text-xl font-medium tracking-tight text-heading"
					>
						Persona
					</h3>
					<SegmentedSwitch
						legend="Persona"
						detail={persona.detail}
						options={PERSONAS}
						value={personaId}
						onChange={setPersona}
						className="mt-5"
					/>
				</section>

				<section
					aria-labelledby="phone-panel-title"
					className="flex min-h-0 flex-col rounded-4xl bg-cream p-5 sm:p-6"
				>
					<h3
						id="phone-panel-title"
						className="text-xl font-medium tracking-tight text-heading"
					>
						Phone
					</h3>
					<div className="mt-5">
						{decision ? (
							<div
								key="choices"
								className="animate-fade-up grid grid-cols-2 gap-2"
							>
								<button
									type="button"
									className="btn btn-light w-full"
									disabled={busy}
									onClick={() => answer("completed", 0)}
								>
									{decision.presented_actions[0].title}
								</button>
								<button
									type="button"
									className="btn btn-light w-full"
									disabled={busy}
									onClick={() => answer("completed", 1)}
								>
									{decision.presented_actions[1].title}
								</button>
								<button
									type="button"
									className="btn col-span-2 w-full bg-bad text-white hover:brightness-95"
									disabled={busy}
									onClick={() => answer("declined")}
								>
									Decline
								</button>
							</div>
						) : (
							<div key="detect" className="animate-fade-up">
								<button
									type="button"
									className="btn btn-primary w-full"
									disabled={busy}
									onClick={runInactivity}
								>
									{busy ? "Asking the engine…" : "Detect inactivity"}
								</button>
								<div className="mt-4">
									<div className="flex items-baseline justify-between gap-2 px-1">
										<label
											htmlFor="inactivity-range"
											className="text-sm text-heading"
										>
											Inactivity time
										</label>
										<span className="text-sm font-medium text-heading tabular-nums">
											{inactivityMinutes} min
										</span>
									</div>
									<input
										id="inactivity-range"
										type="range"
										min={0}
										max={INACTIVITY_STOPS.length - 1}
										step={1}
										value={Math.max(inactivityIndex, 0)}
										onChange={(event) => {
											const next = INACTIVITY_STOPS[Number(event.target.value)];
											if (next !== undefined) setInactivityMinutes(next);
										}}
										className="range"
									/>
									<div className="flex justify-between px-1 text-xs text-caption tabular-nums">
										{INACTIVITY_STOPS.map((stop) => (
											<span key={stop}>{stop}</span>
										))}
									</div>
								</div>
							</div>
						)}
					</div>
					<div
						className="mt-3 space-y-1 px-1 text-sm leading-5"
						aria-live="polite"
					>
						{error && (
							<p role="alert" className="text-bad">
								{error}
							</p>
						)}
						{decision && (
							<p className="text-caption">{shortlistSource(decision.trace)}</p>
						)}
						{result && <p className="text-caption">{result}</p>}
					</div>
				</section>
			</div>
		</div>
	);
}
