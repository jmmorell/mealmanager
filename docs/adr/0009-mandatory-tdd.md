# Test-driven development is mandatory

All behaviour is written test-first, because a failing test gives an agent an executable specification and stops it writing tests that merely confirm its own code. Tests sit at each layer of the hexagon, and integration tests go through the whole API on real SQLite. A test passing on its first run proves nothing until it has been seen to fail.
