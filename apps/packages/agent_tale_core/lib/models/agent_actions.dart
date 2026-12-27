// Which actions a viewer has on an agent: save, use, fork, edit.
import 'agent_model.dart';

/// Why "Use" is unavailable to the viewer.
enum UseLock {
  /// Viewer may chat with the agent.
  none,

  /// Free agent the viewer doesn't own — fork it first, then use the copy.
  forkFirst,

  /// Paid agent the viewer hasn't purchased.
  purchaseRequired,
}

/// Single source of truth for which agent actions a viewer gets, used by the
/// detail screen (and the chat/editor guards). Pure — no I/O, no widgets.
///
/// | Viewer            | Use          | Save   | Fork            | Edit |
/// |-------------------|--------------|--------|-----------------|------|
/// | Creator           | yes          | toggle | hidden          | yes  |
/// | Purchaser         | yes          | toggle | yes             | no   |
/// | Visitor (free)    | forkFirst    | toggle | yes             | no   |
/// | Visitor (paid)    | purchaseReq. | toggle | disabled (paid) | no   |
/// | Guest (signed out)| as visitor, but every tap asks to connect  | no   |
class AgentActions {
  /// Viewer isn't signed in — taps should prompt a connect instead of acting.
  final bool needsWallet;
  final UseLock useLock;
  final bool saved;
  final bool showFork;

  /// Fork is shown but disabled because the agent is paid and not purchased.
  final bool forkNeedsPurchase;
  final bool canEdit;

  const AgentActions({
    required this.needsWallet,
    required this.useLock,
    required this.saved,
    required this.showFork,
    required this.forkNeedsPurchase,
    required this.canEdit,
  });

  bool get canUse => useLock == UseLock.none;
  bool get canFork => showFork && !forkNeedsPurchase;
}

/// True when [wallet] is the agent's creator (case-insensitive — the backend
/// stores wallets with inconsistent casing).
bool isAgentCreator(AgentModel agent, String? wallet) {
  if (agent.isCreator) return true;
  if (wallet == null || wallet.isEmpty || agent.creatorWallet.isEmpty) {
    return false;
  }
  return agent.creatorWallet.toLowerCase() == wallet.toLowerCase();
}

AgentActions agentActionsFor(
  AgentModel agent, {
  required String? wallet,
  required bool signedIn,
}) {
  final guest = !signedIn;
  final creator = !guest && isAgentCreator(agent, wallet);
  final purchased = !guest && !creator && agent.purchased;
  final paid = agent.price > 0;

  final UseLock lock;
  if (creator || purchased) {
    lock = UseLock.none;
  } else {
    lock = paid ? UseLock.purchaseRequired : UseLock.forkFirst;
  }

  return AgentActions(
    needsWallet: guest,
    useLock: lock,
    saved: agent.inLibrary,
    showFork: !creator,
    forkNeedsPurchase: !creator && !purchased && paid,
    canEdit: creator,
  );
}
