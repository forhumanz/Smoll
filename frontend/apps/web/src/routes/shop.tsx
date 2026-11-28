import { createFileRoute } from "@tanstack/react-router";
import { SiteNav } from "#/landing/site-nav";

export const Route = createFileRoute("/shop")({
	component: Shop,
});

// Static demo: the balance never changes and nothing can be bought.
// Prices are placeholders for the demo.
const BALANCE = 120;

const ITEMS = [
	{
		id: "flamingo-float",
		name: "Flamingo float",
		price: 40,
		color: "bg-peach",
		image: "/shop/flamingo-float.png",
	},
	{
		id: "cowboy-hat",
		name: "Cowboy hat",
		price: 60,
		color: "bg-pink-50",
		image: "/shop/cowboy-hat.png",
	},
	{
		id: "denim-set",
		name: "Denim set",
		price: 30,
		color: "bg-teal-50",
		image: "/shop/denim-set.png",
	},
	{
		id: "hoodie",
		name: "Hoodie",
		price: 80,
		color: "bg-blue-50",
		image: "/shop/hoodie.png",
	},
	{
		id: "sunglasses",
		name: "Sunglasses",
		price: 50,
		color: "bg-indigo-50",
		image: "/shop/sunglasses.png",
	},
	{
		id: "beach-outfit",
		name: "Beach outfit",
		price: 70,
		color: "bg-peach",
		image: "/shop/beach-outfit.png",
	},
];

function Shop() {
	return (
		<div className="flex min-h-dvh flex-col">
			<SiteNav
				base="/"
				action={
					<span className="inline-flex min-h-11 items-center gap-2 whitespace-nowrap rounded-full bg-indigo-50 px-3 py-2 text-sm font-medium text-heading">
						{BALANCE}{" "}
						<img src="/berries.png" alt="berries" className="h-5 w-auto" />
					</span>
				}
			/>

			<main className="shell pt-8 pb-section">
				<section aria-labelledby="shop-title" className="flex flex-col gap-4">
					<h1 id="shop-title" className="text-title text-balance text-heading">
						Shop
					</h1>
					<p className="max-w-[38ch] text-lead text-pretty">
						Dress Smoll with the berries you earn while moving.
					</p>
				</section>

				<ul className="mt-12 grid gap-4 sm:grid-cols-2 lg:grid-cols-3 lg:gap-6">
					{ITEMS.map((item) => (
						<li key={item.id}>
							<article
								className={`flex flex-col gap-5 rounded-4xl p-6 sm:p-8 ${item.color}`}
							>
								<div className="flex h-56 items-center justify-center overflow-hidden rounded-3xl bg-white/60">
									<img
										src={item.image}
										alt={item.name}
										className="size-full object-contain"
									/>
								</div>
								<div className="flex items-center justify-between gap-4">
									<h2 className="text-subtitle text-heading">{item.name}</h2>
									<p className="inline-flex items-center gap-1.5 text-sm font-medium text-indigo-700">
										{item.price}{" "}
										<img
											src="/berries.png"
											alt="berries"
											className="h-4 w-auto"
										/>
									</p>
								</div>
								<button
									type="button"
									disabled
									className="btn btn-primary w-full disabled:cursor-not-allowed disabled:opacity-60"
								>
									Buy
								</button>
							</article>
						</li>
					))}
				</ul>
			</main>
		</div>
	);
}
