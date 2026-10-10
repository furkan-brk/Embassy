// SPDX-License-Identifier: MIT
pragma solidity 0.8.24;

/**
 * @title  IEmbassyRegistry
 * @notice The read-only surface of EmbassyRegistry that EmbassyJobs queries via
 *         view calls ("is this node active / which key version is current").
 *         See docs/rfc/zincir-federasyonu.md §3.
 */
interface IEmbassyRegistry {
    /// @notice Whether `node` is currently registered and active.
    /// @param node Node wallet address.
    /// @return True if the node is active.
    function isActive(address node) external view returns (bool);

    /// @notice Current X25519 encryption-key version of `node` (0 = never registered).
    /// @param node Node wallet address.
    /// @return The key version; it is never reset, not even across deregister/register.
    function keyVersionOf(address node) external view returns (uint32);
}
