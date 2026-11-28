import { createFileRoute, redirect } from "@tanstack/react-router";

// The shop now lives at /clothes. Old links to /shop are redirected.
export const Route = createFileRoute("/shop")({
	beforeLoad: () => {
		throw redirect({ to: "/clothes" });
	},
});
