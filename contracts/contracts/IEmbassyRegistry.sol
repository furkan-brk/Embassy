// SPDX-License-Identifier: LicenseRef-PolyForm-Strict-1.0.0
pragma solidity 0.8.24;

/**
 * @title  IEmbassyRegistry
 * @notice The read-only surface of EmbassyRegistry that EmbassyJobs and
 *         EmbassyAgreements query via view calls ("is this node active / which key
 *         version is current / is this wallet one of its officers").
 *         See docs/mimari/rfc/zincir-federasyonu.md §3.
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

    /// @notice Whether `account` is an officer of `node` (ADR-K02), set by the node's owner.
    /// @param node    Node wallet address.
    /// @param account Wallet to check.
    /// @return True if the owner authorised `account` and has not revoked it.
    function isOfficer(address node, address account) external view returns (bool);
}
