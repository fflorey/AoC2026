#!/usr/bin/env python3
"""Advent of Code 2026 - Day 1: Dusty Shed (Part 1 & Part 2)."""

from collections import Counter
from math import prod
from pathlib import Path

TEST_DATA = [
    57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43,
    76, 43, 78, 57, 45, 57, 76, 43, 43, 76,
]


def solve(ids: list[int]) -> tuple[int, int]:
    """Return (part1, part2) answers for the given list of container IDs."""
    counts = Counter(ids)
    # Sort by frequency descending, then by ID for deterministic ordering
    sorted_desc = sorted(counts.items(), key=lambda item: (-item[1], item[0]))
    top_three = [item_id for item_id, _ in sorted_desc[:3]]
    bottom_three = [item_id for item_id, _ in sorted_desc[-3:]]
    return prod(top_three), prod(bottom_three)


def parse_file(path: Path) -> list[int]:
    """Parse one integer ID per line from the given file."""
    with path.open("r", encoding="utf-8") as f:
        return [int(line.strip()) for line in f if line.strip()]


def main() -> None:
    # Verify against the riddle's test data
    test_p1, test_p2 = solve(TEST_DATA)
    assert test_p1 == 186276, f"Test Part 1 failed: expected 186276, got {test_p1}"
    assert test_p2 == 193050, f"Test Part 2 failed: expected 193050, got {test_p2}"
    print(f"Test data passed! Part 1: {test_p1}, Part 2: {test_p2}")

    # Solve for input.long.txt
    input_path = Path(__file__).resolve().parent / "input.long.txt"
    ids = parse_file(input_path)
    p1, p2 = solve(ids)
    print(f"input.long.txt -> Part 1: {p1}, Part 2: {p2}")


if __name__ == "__main__":
    main()
