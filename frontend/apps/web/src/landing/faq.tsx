import { CheckCircleIcon } from "#/ui/icons";
import { Reveal } from "./reveal";
import { SectionHeading } from "./section-heading";

const ITEMS = [
	{
		ask: "Is this a workout app?",
		answer:
			"No. Smoll does not plan sessions. It gets you moving a little, often.",
	},
	{
		ask: "How does it know I am inactive?",
		answer:
			"It notices you have been sitting too long, then reads the context: office, couch, family dinner.",
	},
	{
		ask: "Do I have to take the activities?",
		answer: "No. You can decline. Smoll remembers for the next suggestion.",
	},
	{
		ask: "Are the suggestions the same for everyone?",
		answer:
			"No. They follow the context and the persona: intense, calm or social.",
	},
	{
		ask: "Is this a medical device?",
		answer:
			"No. Smoll talks about activity and breaks, not diagnosis or treatment.",
	},
];

// Product FAQ: question bubble, then the answer.
export function Faq() {
	return (
		<section
			id="faq"
			aria-labelledby="faq-title"
			className="shell scroll-mt-24 pt-8 pb-section max-sm:px-2"
		>
			<Reveal>
				<SectionHeading id="faq-title" title="Questions" />
			</Reveal>
			<Reveal delay={80}>
				<div className="mx-auto mt-10 max-w-3xl rounded-5xl bg-indigo-50 p-5 shadow-soft sm:p-8">
					<ul className="flex flex-col gap-4">
						{ITEMS.map((item) => (
							<li key={item.ask} className="flex flex-col gap-1">
								<span className="self-start rounded-2xl rounded-bl-md bg-white px-3.5 py-1.5 text-sm font-medium text-heading">
									{item.ask}
								</span>
								<span className="flex items-start gap-2 pl-1 text-sm leading-5 text-indigo-700">
									<span className="mt-0.5 shrink-0">
										<CheckCircleIcon size={16} />
									</span>
									{item.answer}
								</span>
							</li>
						))}
					</ul>
				</div>
			</Reveal>
		</section>
	);
}
