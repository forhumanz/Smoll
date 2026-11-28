import {
	PhoneControls,
	PhoneSimulation,
	usePhoneSimulation,
} from "#/demo/phone-simulation";
import { Reveal } from "./reveal";

// The demo sits on the page itself: the phone on the left, its buttons in a small card on the right.
export function DemoSection() {
	const phone = usePhoneSimulation();

	return (
		<section
			id="demo"
			aria-labelledby="demo-title"
			className="shell mt-36 scroll-mt-24 max-sm:px-2"
		>
			<Reveal>
				<h2
					id="demo-title"
					className="text-title mx-auto text-center text-balance text-heading"
				>
					Demo
				</h2>
			</Reveal>
			<div className="demo-stage mt-10 grid grid-cols-[minmax(0,1fr)] items-start justify-items-center gap-8 lg:justify-center lg:mt-14 lg:grid-cols-[auto_auto] lg:gap-14 lg:justify-items-start">
				<Reveal className="flex justify-center">
					<PhoneSimulation state={phone} />
				</Reveal>
				<Reveal delay={100} className="flex justify-center lg:justify-start">
					<PhoneControls state={phone} />
				</Reveal>
			</div>
		</section>
	);
}
