import { Reveal } from "./reveal";
import { SectionHeading } from "./section-heading";

export function HowItWorks() {
	return (
		<section
			id="how"
			aria-labelledby="how-title"
			className="shell scroll-mt-24 pt-8 pb-8"
		>
			<Reveal>
				<SectionHeading
					id="how-title"
					title="How It Works"
					lead="Three moves, one loop. Smoll adjusts to what you actually do."
				/>
			</Reveal>
			<ol className="mt-12 grid gap-4 lg:mt-16 lg:grid-cols-2 lg:gap-6">
				<Step
					n={1}
					kicker="First"
					wide
					color="bg-peach"
					title="Spot inactivity"
					text="Smoll notices you have been sitting too long, at your desk, on the couch or at the table, and picks the right moment to step in."
					image="/how-1.jpg"
				/>
				<Step
					n={2}
					kicker="Secondly"
					color="bg-pink-50"
					title="Suggest an activity"
					text="It offers two options that fit the context and your persona: short and intense, calmer, or something you can share."
					image="/how-2.png"
				/>
				<Step
					n={3}
					kicker="Finally"
					color="bg-teal-50"
					title="Learn from your reply"
					text="You accept, change your mind or decline. Smoll remembers for the next suggestion."
					image="/how-3.jpg"
				/>
			</ol>
			<h3 className="mt-16 text-subtitle text-balance text-heading lg:mt-24">
				Meet Smoll
			</h3>
			<ol className="mt-8 grid gap-4 lg:mt-10 lg:grid-cols-3 lg:gap-6">
				<Step
					n={1}
					kicker="Starting out"
					color="bg-blue-50"
					title="Smoll starts small"
					text="A first little movement, and a first suggestion. Smoll is still learning how you move."
					image="/smoll-bebe.png"
				/>
				<Step
					n={2}
					kicker="Growing up"
					color="bg-pink-50"
					title="Smoll learns with you"
					text="Every reply you give, accept, change or decline, shapes the next suggestion."
					image="/smoll-adolescent.png"
				/>
				<Step
					n={3}
					kicker="Fully grown"
					color="bg-teal-50"
					title="Smoll knows your rhythm"
					text="Suggestions fit your context and your persona, with the least possible effort."
					image="/smoll-adulte.png"
				/>
			</ol>
		</section>
	);
}

function Step({
	n,
	kicker,
	wide = false,
	color,
	title,
	text,
	image,
}: {
	n: number;
	kicker: string;
	wide?: boolean;
	color: string;
	title: string;
	text: string;
	image: string;
}) {
	return (
		<li className={`flex ${wide ? "lg:col-span-2" : ""}`}>
			<Reveal delay={(n - 1) * 120} className="flex w-full">
				<article
					className={`grid w-full gap-6 rounded-4xl p-6 sm:p-8 ${wide ? "lg:grid-cols-2 lg:items-center lg:gap-10" : ""} ${color}`}
				>
					<div
						className={`overflow-hidden rounded-3xl bg-white ${wide ? "h-52 sm:h-64 lg:h-72" : "h-44 sm:h-52"}`}
					>
						<img src={image} alt="" className="size-full object-contain" />
					</div>
					<div className="flex flex-col gap-2">
						<p className="text-sm font-medium text-indigo-700">{kicker}</p>
						<h3 className="text-subtitle text-balance text-heading">{title}</h3>
						<p className="text-pretty">{text}</p>
					</div>
				</article>
			</Reveal>
		</li>
	);
}
