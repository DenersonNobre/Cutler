# Architecture Guidelines (Base Pack)

- **Vertical Slice Architecture (VSA):** Code that changes together stays together; declare dependency ports inside the feature slice (ISP).
- **Pure Domain Core:** Domain and handlers must not import database drivers, HTTP frameworks, or JSON serializers directly (DIP); inject adapters at the boundary.
- **Expected Failures as Result:** Model expected domain/validation failures with `Result<T>` / `Either`; reserve exceptions for unexpected infrastructure failures.
- **Encapsulation:** Protect invariants; avoid public setters without validation.
- **Style:** Shallow nesting (prefer early returns), no magic strings, and small single-purpose functions.
- **Testing Pyramid:** Unit tests with fakes, contract tests on ports, integration tests on adapters, and minimal E2E tests.
