# Upstream reading for s01 — the abstract base class.
#
# Source: mem0ai/mem0 @ 70bc9e51d57fe005d02b7b6d81b56476bade3cb3
#   mem0/memory/base.py
#
# This is the entirety of base.py — it is small on purpose. Read it
# beside agents/s01-memory-base/memory.go and notice how a 60-line file
# pins down the contract that the rest of mem0 implements.
#
# License: Apache-2.0. See LICENSE.

from abc import ABC, abstractmethod


class MemoryBase(ABC):
    @abstractmethod
    def get(self, memory_id):
        """
        Retrieve a memory by ID.

        Args:
            memory_id (str): ID of the memory to retrieve.

        Returns:
            dict: Retrieved memory.
        """
        pass

    @abstractmethod
    def get_all(self):
        """
        List all memories.

        Returns:
            list: List of all memories.
        """
        pass

    @abstractmethod
    def update(self, memory_id, data):
        """
        Update a memory by ID.

        Args:
            memory_id (str): ID of the memory to update.
            data (str): New content to update the memory with.

        Returns:
            dict: Success message indicating the memory was updated.
        """
        pass

    @abstractmethod
    def delete(self, memory_id):
        """
        Delete a memory by ID.

        Args:
            memory_id (str): ID of the memory to delete.
        """
        pass

    @abstractmethod
    def history(self, memory_id):
        """
        Get the history of changes for a memory by ID.

        Args:
            memory_id (str): ID of the memory to get history for.

        Returns:
            list: List of changes for the memory.
        """
        pass

# ──────────────────────────────────────────────────────────────────────────────
# Reading exercise
#
# 1. Notice what's MISSING: no `add`. Why?
#    Because the read-side methods have a stable shape across every backend
#    (hosted MemoryClient, OSS Memory, future graph-only impl), but `add`
#    diverges:
#      • MemoryClient.add ── POSTs the raw messages to api.mem0.ai
#      • Memory.add       ── runs an LLM locally to extract facts, then
#                            ADD/UPDATE/DELETE decisions against the vector
#                            store; arguments include user_id/agent_id/run_id
#                            namespaces and metadata.
#    Putting only the read methods on the base class is intentional API
#    discipline: it prevents accidentally promising the same write semantics
#    everywhere.
#
# 2. Notice `get_all` has NO arguments in the abstract, but every
#    implementation accepts user_id/agent_id/run_id/limit/filters keyword args.
#    Python lets you tighten an abstract signature in the concrete class.
#    In the Go port we instead pass a Scope struct explicitly — same
#    semantics, just less magic.
#
# 3. The docstring for `delete` does NOT promise that history goes away.
#    That is the deliberate design choice we honour in agents/s01-memory-base
#    by keeping history[id] alive after Delete. If you find the actual
#    upstream implementation in mem0/memory/main.py, you'll see the SQLite
#    history table is left untouched on delete — it just appends a row with
#    op="DELETE".
# ──────────────────────────────────────────────────────────────────────────────
