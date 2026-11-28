import { Reveal } from "./reveal";
import { SectionHeading } from "./section-heading";

// Why Smoll exists: small, frequent moves instead of long workouts.
export function Why() {
	return (
		<section
			id="why"
			aria-labelledby="why-title"
			className="shell scroll-mt-24 pt-section pb-8"
		>
			<Reveal>
				<SectionHeading
					id="why-title"
					title="Why"
					lead="Move a little, often, instead of one long workout."
				/>
			</Reveal>
			<Reveal delay={80}>
				<div className="mt-10 flex flex-col gap-6 rounded-5xl bg-peach px-6 py-10 text-lead text-pretty sm:px-10 sm:py-14 lg:px-16">
					<p>
						Sitting for hours is one of the most common everyday health risks,
						and it is easy to overlook. Alan wants its members to stay in the
						best possible health, and short, well-timed movements are a simple
						way to build that habit into the day.
					</p>
					<p>
						Most health apps push long workouts. That is not the best way to
						fight sitting all day.
					</p>
					<p>
						Our approach is different. We try to get people moving regularly,
						almost without them noticing.
					</p>
					<p>
						Smoll spots inactivity, a model reads the context, then offers two
						activities. You can also decline. That is how suggestions get more
						relevant.
					</p>
					<p>
						You spend less time sitting still, with the least possible effort.
					</p>
				</div>
			</Reveal>
		</section>
	);
}
