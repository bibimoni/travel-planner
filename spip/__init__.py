"""spip — Shared-Party Itinerary Planner.

Reference implementation accompanying the methods paper. Implements the
experimental core defined in SPEC_CORE.md: typed instances, canonical
earliest-departure evaluation under FIFO time-dependent travel, greedy /
local-search / fairness-aware ALNS solvers, an exact enumerator for small
instances, sequential K alternatives with an explicit Jaccard floor, and an
independent feasibility checker.
"""

__version__ = "0.1.0"
