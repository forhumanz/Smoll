import { describe, expect, it } from "vitest";
import { REPO_URL } from "./release";

describe("REPO_URL", () => {
	it("points at the public GitHub repo", () => {
		expect(REPO_URL).toBe("https://github.com/smoll/smoll");
	});
});
