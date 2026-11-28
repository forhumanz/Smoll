import { ArrowDownIcon } from "#/ui/icons";

// The hero sells the gesture with the Smoll mascot, alone on the right.
export function Hero() {
	return (
		<section
			aria-labelledby="hero-title"
			className="shell grid items-center gap-x-10 lg:items-start gap-y-10 pt-8 pb-section sm:pt-12 lg:min-h-[calc(100dvh-92px)] lg:grid-cols-[minmax(0,1fr)_auto] lg:pb-0 lg:pt-0"
		>
			<div className="relative flex flex-col items-center gap-6 text-center lg:z-10 lg:-ml-8 lg:w-140 lg:shrink-0 lg:pt-43 xl:-ml-12 lg:items-start lg:text-left">
				<h1 id="hero-title" className="text-display text-heading">
					<span className="block text-balance xl:whitespace-nowrap">
						Get up
					</span>
					<span className="block text-indigo-500 xl:whitespace-nowrap">
						right on time.
					</span>
				</h1>
				<p className="animate-fade-up max-w-[38ch] text-lead text-pretty [animation-delay:80ms]">
					Your calendar, the weather and your sensors already know. Smoll brings
					those signals together and suggests a short break in one or two
					sentences.
				</p>
				<div className="animate-fade-up flex flex-wrap justify-center gap-3 [animation-delay:160ms] lg:justify-start">
					<a
						href="#demo"
						className="btn btn-primary min-h-12 sm:min-h-14 sm:px-7 sm:text-lg"
					>
						See the demo
						<ArrowDownIcon />
					</a>
					<a
						href="#how"
						className="btn btn-light min-h-12 sm:min-h-14 sm:px-7 sm:text-lg"
					>
						How it works
					</a>
				</div>
			</div>

			<div className="flex justify-center lg:self-end">
				<img
					src="/mo2.webp"
					alt=""
					width={1024}
					height={1024}
					className="hero-moment"
				/>
			</div>
		</section>
	);
}
