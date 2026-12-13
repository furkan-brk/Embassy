// Node API calls for Owner & Officer governance (F-UI-20, ADR-K01/K02):
// finalized + pending Officers, SetOfficer challenge/submit/cancel, and
// emergency FreezeNode challenge/submit.
import '../../model/node/node_models.dart';
import '../../model/node/node_officers_models.dart';
import 'node_api.dart';

extension NodeOfficersApi on NodeApi {
  Future<NodeResult<NodeOfficersSnapshot>> officersSnapshot() => send(
        'GET',
        '/api/v1/officers',
        parse: (j) => NodeOfficersSnapshot.fromJson(NodeApi.map(j)),
      );

  /// Admin/Operator proposes (or Owner initiates) an Officer add/remove.
  /// Returns an EIP-712 `SetOfficer` challenge and persists the proposal on the
  /// node so the Owner can sign it from their wallet.
  Future<NodeResult<NodeOwnerActionResult>> proposeOfficerChange({
    required String officer,
    required bool active,
  }) =>
      send(
        'PUT',
        '/api/v1/officers',
        body: <String, dynamic>{
          'officer': officer.trim(),
          'active': active,
        },
        parse: (j) => NodeOwnerActionResult.fromJson(NodeApi.map(j)),
      );

  /// Cancels an unsigned (`awaiting_owner_sig`) Officer proposal.
  Future<NodeResult<NodeOwnerActionResult>> cancelOfficerProposal({
    required String officer,
    required bool active,
  }) =>
      send(
        'PUT',
        '/api/v1/officers',
        body: <String, dynamic>{
          'officer': officer.trim(),
          'active': active,
          'cancelProposal': true,
        },
        parse: (j) => NodeOwnerActionResult.fromJson(NodeApi.map(j)),
      );

  /// Submits the Owner's EIP-712 `SetOfficer` signature for on-chain relay by
  /// the node Operator wallet.
  Future<NodeResult<NodeOwnerActionResult>> submitOfficerChange({
    required String officer,
    required bool active,
    required String deadline,
    required String ownerSig,
  }) =>
      send(
        'PUT',
        '/api/v1/officers',
        body: <String, dynamic>{
          'officer': officer.trim(),
          'active': active,
          'deadline': deadline,
          'ownerSig': ownerSig,
        },
        parse: (j) => NodeOwnerActionResult.fromJson(NodeApi.map(j)),
      );

  /// Requests the Owner EIP-712 `FreezeNode` typed-data challenge.
  Future<NodeResult<NodeOwnerActionResult>> requestFreezeChallenge() => send(
        'POST',
        '/api/v1/node/freeze',
        body: const <String, dynamic>{},
        parse: (j) => NodeOwnerActionResult.fromJson(NodeApi.map(j)),
      );

  /// Submits the Owner's EIP-712 `FreezeNode` signature to halt the node on
  /// `EmbassyRegistry v2`.
  Future<NodeResult<NodeOwnerActionResult>> submitFreezeNode({
    required String deadline,
    required String ownerSig,
  }) =>
      send(
        'POST',
        '/api/v1/node/freeze',
        body: <String, dynamic>{
          'deadline': deadline,
          'ownerSig': ownerSig,
        },
        parse: (j) => NodeOwnerActionResult.fromJson(NodeApi.map(j)),
      );
}
