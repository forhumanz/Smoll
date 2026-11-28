import { createFileRoute, Link } from "@tanstack/react-router";

export const Route = createFileRoute("/shop")({
	component: Shop,
});

// Static demo: the balance never changes and nothing can be bought.
// Names, prices and images are placeholders until the real clothes are provided.
const BALANCE = 120;

const ITEMS = [
	{ id: "clothing-1", name: "Clothing 1", price: 40, color: "bg-peach" },
	{ id: "clothing-2", name: "Clothing 2", price: 60, color: "bg-pink-50" },
	{ id: "clothing-3", name: "Clothing 3", price: 30, color: "bg-teal-50" },
	{ id: "clothing-4", name: "Clothing 4", price: 80, color: "bg-blue-50" },
	{ id: "clothing-5", name: "Clothing 5", price: 50, color: "bg-indigo-50" },
	{ id: "clothing-6", name: "Clothing 6", price: 70, color: "bg-peach" },
];

function Shop() {
	return (
		<div className="flex min-h-dvh flex-col">
			<header className="shell flex items-center justify-between gap-4 pt-6 pb-4">
				<Link
					to="/"
					title="Home"
					aria-label="Smoll, back to home"
					className="text-[26px] leading-none font-bold tracking-tight text-heading"
				>
					Smoll
				</Link>
				<p className="inline-flex items-center gap-2 rounded-full bg-white px-4 py-2 text-sm font-medium text-heading shadow-soft">
					{BALANCE}{" "}
					<img src="/berries.png" alt="berries" className="h-5 w-auto" />
				</p>
			</header>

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
								<div className="flex h-56 items-center justify-center rounded-3xl border-2 border-dashed border-white bg-white/60 text-sm text-caption">
									Placeholder image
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
