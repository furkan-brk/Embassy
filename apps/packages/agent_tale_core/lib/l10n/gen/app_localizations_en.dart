// ignore: unused_import
import 'package:intl/intl.dart' as intl;
import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for English (`en`).
class AppLocalizationsEn extends AppLocalizations {
  AppLocalizationsEn([String locale = 'en']) : super(locale);

  @override
  String get runDispatch => 'Workflow dispatch';

  @override
  String get runApproval => 'Approval';

  @override
  String get runExternal => 'External action';

  @override
  String get runAccepted => 'Acknowledged';

  @override
  String get runRejected => 'Rejected';

  @override
  String get runApproved => 'Approved';

  @override
  String get runCheckReceipt => 'Receipt unconfirmed. Check before resending.';

  @override
  String get dmProject => 'Continue in a project';

  @override
  String get dmGoal => 'Project goal';

  @override
  String get dmGoalHint => 'For example, identify next month’s shipping risks';

  @override
  String get dmEvidence => 'Lore comparison';

  @override
  String get dmNoSource => 'Continue without a source';

  @override
  String get dmSourcesUnavailable =>
      'Lore is unavailable. Retry to attach a source.';

  @override
  String get dmLocal =>
      'Research and execution use a local model. No extra credits or external actions.';

  @override
  String get dmSuggest => 'Suggest a research team';

  @override
  String get dmResearch => 'Research';

  @override
  String get dmApplication => 'Execution plan';

  @override
  String get dmTree => 'Party tree';

  @override
  String get dmLead => 'Lead agent';

  @override
  String get dmSequential => 'Sequential';

  @override
  String get dmParallel => 'Parallel';

  @override
  String get dmRecent => 'Recent runs';

  @override
  String get dmNoRuns => 'No runs yet.';

  @override
  String get dmCatalog => 'Agents searched';

  @override
  String get dmRestricted => 'Other matches requiring access';

  @override
  String get dmInstance => 'Personal instance';

  @override
  String get dmCalls => 'Maximum agent calls';

  @override
  String get dmRunResearch => 'Start research';

  @override
  String get dmPrepare => 'Prepare a plan from these findings';

  @override
  String get dmApprove => 'Approve the plan and Party tree';

  @override
  String get dmJoint =>
      'Approval covers these tasks and this team together. The plan runs once.';

  @override
  String get dmCancel => 'Cancel run';

  @override
  String get dmHome => 'Back to projects';

  @override
  String get dmResult => 'Result';

  @override
  String get dmDraft => 'Draft';

  @override
  String get dmQueued => 'Queued';

  @override
  String get dmAwaiting => 'Awaiting approval';

  @override
  String get dmRunning => 'Running';

  @override
  String get dmComplete => 'Completed';

  @override
  String get dmCancelled => 'Cancelled';

  @override
  String get dmBlocked => 'Access or version changed';

  @override
  String get dmInterrupted => 'Interrupted';

  @override
  String get dmFailed => 'Not completed';

  @override
  String get dmNoTeam => 'No agents are available to you. Check access.';

  @override
  String get dmPartialSearch =>
      'Partial search. The local model could not prepare a plan. Showing keyword matches.';

  @override
  String get dmFailure =>
      'Request failed. Check the connection, local model and source access. Verify the run in recent history.';

  @override
  String get finterBasketNote =>
      'The customer saw this offer at checkout. Only the receipt amount linked to the redeemed coupon is shown.';

  @override
  String get finterLinkedBasket => 'Linked receipt total';

  @override
  String get loreSavedSources => 'Saved comparisons';

  @override
  String get loreCompareSources => 'Compare sources';

  @override
  String get loreSaveSources => 'Save comparison';

  @override
  String get loreClearSelection => 'Clear selection';

  @override
  String get loreSourcesUnavailable =>
      'A source may have been deleted, access may have changed, or a service may be unavailable. Check the sources again.';

  @override
  String get loreNoSavedSources =>
      'No comparisons yet. Select up to eight search results to save a comparison.';

  @override
  String get loreSourceChanged => 'Source changed';

  @override
  String get loreReviewAgain =>
      'A source changed before saving. Review the updated content and save again.';

  @override
  String get loreOriginCount => 'Distinct origins / selected sources';

  @override
  String get loreNewDecision =>
      'Sources have changed. Save the updated sources and approve a new plan before starting another run.';

  @override
  String get loreAffectedUnavailable =>
      'Linked Party runs are currently unavailable.';

  @override
  String get loreNoAffected => 'No Party runs use this comparison.';

  @override
  String get loreAffected => 'Runs using these sources';

  @override
  String get loreAtSave => 'When saved';

  @override
  String get loreNow => 'Current version';

  @override
  String get runCreditsConfirmed => 'Debited';

  @override
  String get runMemoryRecorded => 'Saved';

  @override
  String get runMemorySkipped => 'Skipped by policy';

  @override
  String get runMemoryPartial => 'Some entries skipped';

  @override
  String get runReceiptPending => 'Pending';

  @override
  String get runReceiptUnknown => 'Unconfirmed';

  @override
  String get runReceiptUnneeded => 'Not required';

  @override
  String get runHistoryUnavailable => 'Run history is unavailable.';

  @override
  String get runHistoryLegacy => 'This run predates detailed receipts.';

  @override
  String get finterDecisionHistory => 'Decision history';

  @override
  String get finterHistoryProposed => 'Offer prepared';

  @override
  String get finterHistoryApproved => 'Approved';

  @override
  String get finterHistorySnoozed => 'Postponed';

  @override
  String get finterHistoryDismissed => 'Dismissed';

  @override
  String get finterHistoryStarted => 'Campaign started';

  @override
  String get finterHistoryStopped => 'Campaign stopped';

  @override
  String get finterHistoryMeasured => 'Measurement completed';

  @override
  String get finterHistoryGap => 'Average days between visits';

  @override
  String get finterHistoryLastVisit => 'Days since last visit';

  @override
  String get finterHistoryNoEvents => 'No recorded decisions yet.';

  @override
  String get finterHistoryRule => 'Rule-based offer';

  @override
  String get finterHistoryAssisted => 'AI-assisted offer';

  @override
  String get finterHistoryStale =>
      'This offer has changed. Refresh to see the latest version.';

  @override
  String get finterHistoryOwner => 'Business owner';

  @override
  String get finterHistoryManager => 'Manager';

  @override
  String get finterHistoryCashier => 'Till';

  @override
  String get finterNavMore => 'More';

  @override
  String finterOfferForCustomer(String alias, String offer) {
    return '$alias · $offer';
  }

  @override
  String finterOfferNextOrderDiscount(int discount) {
    return '$discount% off the next order';
  }

  @override
  String finterOfferSecondVisitDiscount(int discount) {
    return '$discount% off the second visit';
  }

  @override
  String finterOfferTreat(String amount) {
    return 'A $amount treat on the next visit';
  }

  @override
  String finterOfferTimeSlot(String day, String from, String to) {
    return '$day $from–$to';
  }

  @override
  String finterOfferHourlyDiscount(String period, int discount) {
    return '$discount% off on $period';
  }

  @override
  String finterOfferAddOn(String product, String price) {
    return 'Offer $product as an add-on for $price';
  }

  @override
  String finterOfferProductPromotion(String product) {
    return 'Offer a tasting or discount on $product';
  }

  @override
  String finterOfferEarlyLeave(String period) {
    return 'Let one team member leave early on $period';
  }

  @override
  String finterOfferReduceProduction(String product, int units) {
    return 'Reduce daily production of $product by $units';
  }

  @override
  String get finterOfferDetails => 'Details';

  @override
  String get finterOfferCalculation => 'Calculation';

  @override
  String get finterOfferEstimatedImpact => 'Estimated impact';

  @override
  String get finterBranchLoading => 'Loading branches…';

  @override
  String get finterPickBusiness => 'Choose a business';

  @override
  String get finterNewBusiness => 'Create a new business';

  @override
  String get finterManageBusinesses => 'Manage businesses';

  @override
  String get finterSwitchBusiness => 'Switch business';

  @override
  String get finterBusinessWide => 'Business-wide';

  @override
  String get finterTodayQueueHint =>
      'Review the evidence before approving an offer. An offer becomes active only after approval.';

  @override
  String finterTodayWaiting(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count offers waiting',
      one: '1 offer waiting',
      zero: 'No offers waiting',
    );
    return '$_temp0';
  }

  @override
  String finterTodayShowAll(int count) {
    return 'Show all $count decisions';
  }

  @override
  String get finterTodayShowFewer => 'Show fewer decisions';

  @override
  String get finterTodayNoReceipts => 'No receipts were recorded for this day.';

  @override
  String finterSalesNoReceipts(String period) {
    return 'No receipts were recorded for $period.';
  }

  @override
  String get publicImportSignIn => 'Sign in to import';

  @override
  String get publicImportFailed => 'The listing could not be imported.';

  @override
  String get publicImportDone => 'Task template imported.';

  @override
  String get tryTaleTitle => 'Try an example workflow';

  @override
  String get tryTaleDescription =>
      'See how a workflow turns an input into a result. This example changes text to uppercase.';

  @override
  String get tryTaleName => 'Example: Uppercase text';

  @override
  String get tryTaleSteps => 'Workflow steps';

  @override
  String get tryTaleStart => 'Start';

  @override
  String get tryTaleTransform => 'Change to uppercase';

  @override
  String get tryTaleEnd => 'End';

  @override
  String get tryTaleInput => 'Example input';

  @override
  String get tryTaleCost =>
      '0 credits. No AI provider or external connection needed.';

  @override
  String get tryTaleSignIn => 'Sign in to run';

  @override
  String get tryTaleSaveFailed =>
      'The example workflow could not be saved. Try again.';

  @override
  String get tryTaleRunFailed =>
      'The example run could not be confirmed. Try again.';

  @override
  String get taleNewBlank => 'Create a blank workflow';

  @override
  String get taleListLoadFailed => 'Could not load your workflows.';

  @override
  String get runResultOutput => 'Output';

  @override
  String get runResultCopy => 'Copy output';

  @override
  String get runResultCopied => 'Output copied.';

  @override
  String get runResultCopyFailed => 'Could not copy the output.';

  @override
  String get runResultEmpty => 'The workflow completed without an output.';

  @override
  String get runResultEdit => 'Edit workflow';

  @override
  String get runResultDetails => 'Run details';

  @override
  String get runResultLoadFailed => 'Could not load this run.';

  @override
  String get runResultConnectionLost =>
      'The latest status is unavailable. Reconnecting…';

  @override
  String get runResultFailedStep => 'View failed step';

  @override
  String get runResultFailure => 'The workflow stopped before it could finish.';

  @override
  String get agentResumeSaved => 'This agent is already in your collection.';

  @override
  String get commonCancel => 'Cancel';

  @override
  String get formDiscardTitle => 'Discard unsaved changes?';

  @override
  String get formDiscardMessage => 'Your changes have not been saved.';

  @override
  String get formDiscardAction => 'Discard changes';

  @override
  String get commonSave => 'Save';

  @override
  String get commonClose => 'Close';

  @override
  String get apiErrorNetwork =>
      'Couldn\'t reach Agent Tale. Check your connection and try again.';

  @override
  String get apiErrorAuth => 'Your session has ended. Sign in again.';

  @override
  String get apiErrorForbidden => 'You don\'t have permission to do that.';

  @override
  String get apiErrorNotFound =>
      'It\'s no longer there — it may have been removed.';

  @override
  String get apiErrorConflict =>
      'It changed in the meantime. Refresh and try again.';

  @override
  String get apiErrorFull => 'There\'s no room left.';

  @override
  String get apiErrorCredits => 'Not enough credits.';

  @override
  String get apiErrorGeneric => 'Something went wrong. Try again.';

  @override
  String get demoDataBanner =>
      'Sample data — this page is not connected to your account yet.';

  @override
  String get demoDataBannerSemantics => 'Sample data notice';

  @override
  String get reflexDemoDetail =>
      'Arming, editing and saving reflexes are turned off until Reflexes runs for real.';

  @override
  String get engineDemoDetail =>
      'It shows one sample agent; only the Sigil engine renders today, Character and Scene are planned.';

  @override
  String get notFoundEyebrow => '404';

  @override
  String get notFoundTitle => 'This page doesn\'t exist';

  @override
  String notFoundBody(String path) {
    return 'Nothing lives at $path. The link may be old or mistyped.';
  }

  @override
  String get notFoundHome => 'Go to Discover';

  @override
  String get commonDelete => 'Delete';

  @override
  String get commonRetry => 'Retry';

  @override
  String get commonBack => 'Back';

  @override
  String get commonSend => 'Send';

  @override
  String get commonDismiss => 'Dismiss';

  @override
  String get authShowPassword => 'Show password';

  @override
  String get authHidePassword => 'Hide password';

  @override
  String get commonLoading => 'Loading…';

  @override
  String get commonSearchHint => 'Search agents, workflows, missions…';

  @override
  String get brandName => 'AGENT TALE';

  @override
  String get brandTagline => 'AUTOMATION BRIDGE';

  @override
  String get brandShort => 'TALE';

  @override
  String get appTitle => 'Agent Tale';

  @override
  String pageTitleAgentDetail(String name) {
    return '$name — Agent Tale';
  }

  @override
  String pageTitleAgentChat(String name) {
    return 'Chat with $name — Agent Tale';
  }

  @override
  String get navDiscover => 'Discover';

  @override
  String get navCollection => 'Collection';

  @override
  String get navCreateAgent => 'Create Agent';

  @override
  String get navCreate => 'Create';

  @override
  String get navGuilds => 'Guilds';

  @override
  String get navDungeonMaster => 'Dungeon Master';

  @override
  String get navMissions => 'Workflows';

  @override
  String get navLegend => 'Legend';

  @override
  String get navReflexes => 'Reflexes';

  @override
  String get navLore => 'Lore';

  @override
  String get navTesterSquad => 'Tester Squad';

  @override
  String get navSettings => 'Settings';

  @override
  String get navWallet => 'Wallet';

  @override
  String get navMore => 'More';

  @override
  String get navGroupExplore => 'EXPLORE';

  @override
  String get navGroupKnowledge => 'LORE';

  @override
  String get navGroupCommunity => 'COMMUNITY';

  @override
  String get navGroupMissions => 'Automation';

  @override
  String get navGroupAccount => 'ACCOUNT';

  @override
  String get shellGuest => 'Guest';

  @override
  String get shellLogout => 'Log out';

  @override
  String get shellBrandSemantics => 'Agent Tale — Discover';

  @override
  String get shellSignInUp => 'Sign In / Sign Up';

  @override
  String get authSignIn => 'Sign In';

  @override
  String get authSignUp => 'Sign Up';

  @override
  String get authWelcomeTitle => 'Welcome back';

  @override
  String get authWelcomeBody =>
      'Sign in to your Agent Tale account to continue.';

  @override
  String get authCreateTitle => 'Create your account';

  @override
  String get authCreateBody =>
      'Join Agent Tale to build, share, and run AI agents.';

  @override
  String get authEmailLabel => 'Email';

  @override
  String get authEmailHint => 'you@example.com';

  @override
  String get authPasswordLabel => 'Password';

  @override
  String get authPasswordHint => 'Password';

  @override
  String get authFullNameLabel => 'Full name';

  @override
  String get authFullNameHint => 'Your name';

  @override
  String get authForgot => 'Forgot?';

  @override
  String get authRememberMe => 'Remember me';

  @override
  String get authSignInCta => 'Sign In';

  @override
  String get authSignUpCta => 'Create Account';

  @override
  String get authForgotTitle => 'Reset your password';

  @override
  String get authForgotBody =>
      'Enter the email tied to your account and we\'ll send you a reset link.';

  @override
  String get authSendLink => 'Send Link';

  @override
  String get authBackToSignIn => 'Back to Sign In';

  @override
  String get authProvidersTitle => 'Or continue with';

  @override
  String get authGoogle => 'Continue with Google';

  @override
  String get authMetaMask => 'Connect with MetaMask';

  @override
  String get authMetaMaskMissing =>
      'MetaMask not detected. Install the wallet to continue.';

  @override
  String get authOr => 'or';

  @override
  String get authSetUsernameTitle => 'Choose a username';

  @override
  String get authSetUsernameBody =>
      'Pick a display name for your Agent Tale profile. This is how others will see you.';

  @override
  String get authUsernameLabel => 'Username';

  @override
  String get authUsernameHint => 'e.g. pixel_wizard';

  @override
  String get authUsernameEmpty => 'Please enter a username.';

  @override
  String get authSaveContinue => 'Save & Continue';

  @override
  String get authErrorEmail => 'Enter a valid email address.';

  @override
  String get authErrorPassword => 'Enter your password.';

  @override
  String get authErrorPasswordLen => 'Password must be at least 8 characters.';

  @override
  String get authAgreePrefix => 'I agree to the ';

  @override
  String get authTermsLink => 'Terms & Privacy';

  @override
  String get authTermsTitle => 'Terms & Privacy';

  @override
  String get authTermsAgree => 'I Agree';

  @override
  String get authTermsSection1Title => '1. Acceptance of Terms';

  @override
  String get authTermsSection1Body =>
      'By creating an account you agree to use Agent Tale in accordance with these terms. This is placeholder copy — replace it with your finalized legal text before launch.';

  @override
  String get authTermsSection2Title => '2. Privacy & Data';

  @override
  String get authTermsSection2Body =>
      'We store the minimum data needed to run your account: your username, email, and on-chain wallet identity. This is placeholder copy — replace it with your finalized privacy policy.';

  @override
  String get authTermsSection3Title => '3. On-Chain Activity';

  @override
  String get authTermsSection3Body =>
      'Credit balances and certain actions settle on the Monad testnet. Transactions are public and irreversible. This is placeholder copy — replace it with your finalized on-chain disclosure.';

  @override
  String get walletPasswordResetSent =>
      'If that email is registered, a password reset link is on its way.';

  @override
  String get walletEditUsername => 'Edit username';

  @override
  String get walletEditUsernameTitle => 'Change username';

  @override
  String get walletUsernameHint => 'Username';

  @override
  String get walletUsernameEmpty => 'Username can\'t be empty.';

  @override
  String get guildSubtitle =>
      'Join a community of builders, or start your own.';

  @override
  String get guildSearchGuilds => 'Search guilds…';

  @override
  String get guildScopeAll => 'All';

  @override
  String get guildScopeOpen => 'Open to join';

  @override
  String get guildScopeMine => 'My guilds';

  @override
  String get guildSortMostMembers => 'Most members';

  @override
  String get guildSortNewest => 'Newest';

  @override
  String get guildSortName => 'Name';

  @override
  String get guildMemberBadge => 'Member';

  @override
  String guildMemberCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count members',
      one: '1 member',
    );
    return '$_temp0';
  }

  @override
  String guildSharedAgentCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count agents',
      one: '1 agent',
    );
    return '$_temp0';
  }

  @override
  String get guildAddAgents => 'Add Agents';

  @override
  String get guildAddAgentsTitle => 'Add agents from your Collection';

  @override
  String guildAddAgentsBody(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count slots left in this guild.',
      one: '1 slot left in this guild.',
      zero: 'The guild is full.',
    );
    return '$_temp0';
  }

  @override
  String get guildAddAgentsSearch => 'Search your agents…';

  @override
  String get guildAddAgentsLoadFailed => 'Your Collection could not be loaded.';

  @override
  String get guildAddAgentsEmptyTitle => 'Your Collection is empty';

  @override
  String get guildAddAgentsEmptyBody =>
      'Save agents from Discover, then add them to a guild.';

  @override
  String get guildAddAgentsBrowse => 'Browse Discover';

  @override
  String guildAddAgentsNoMatch(String query) {
    return 'No agents match “$query”';
  }

  @override
  String get guildAddAgentsHint =>
      'Pick the agents this guild should work with.';

  @override
  String guildAddAgentsSelected(int count, int slots) {
    return '$count of $slots selected';
  }

  @override
  String guildAddAgentsConfirm(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Add $count agents',
      one: 'Add 1 agent',
      zero: 'Add',
    );
    return '$_temp0';
  }

  @override
  String get guildAddAgentsInGuild => 'In guild';

  @override
  String guildAddAgentsTile(String name) {
    return 'Select $name';
  }

  @override
  String guildAddAgentsTileSelected(String name) {
    return '$name, selected';
  }

  @override
  String guildAddAgentsTileInGuild(String name) {
    return '$name, already in the guild';
  }

  @override
  String get guildAddAgentsFull => 'Guild is full';

  @override
  String guildAddAgentsDone(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count agents added to the guild.',
      one: '1 agent added to the guild.',
    );
    return '$_temp0';
  }

  @override
  String guildRemoveAgent(String name) {
    return 'Remove $name from the guild';
  }

  @override
  String get dungeonMasterKeywordNote =>
      'AI was unavailable, so this team was matched by keywords.';

  @override
  String get guildEmptyCta => 'Create the first Guild';

  @override
  String guildNoResultsTitle(Object p0) {
    return 'No guilds match “$p0”';
  }

  @override
  String get guildNoResultsBody =>
      'Try a broader term, or browse similar guilds below.';

  @override
  String get guildScopeEmptyMineTitle => 'You haven\'t joined a guild yet';

  @override
  String get guildScopeEmptyMineBody =>
      'Join one from the full list, or start your own.';

  @override
  String get guildScopeEmptyOpenTitle => 'You\'re in every guild here';

  @override
  String get guildScopeEmptyOpenBody =>
      'Nothing left to join in this list — try a different search.';

  @override
  String get collectionEyebrow => 'YOUR ROSTER';

  @override
  String get collectionTitle => 'Collection';

  @override
  String collectionCount(Object p0, Object p1) {
    return '$p0 agents · $p1 created by you';
  }

  @override
  String get collectionSearchHint => 'Search your collection…';

  @override
  String get collectionSourceAll => 'All';

  @override
  String get collectionSourceSaved => 'Saved';

  @override
  String get collectionSourceMine => 'Created by me';

  @override
  String get collectionSortLabel => 'Sort';

  @override
  String get collectionSortRecent => 'Recently added';

  @override
  String get collectionSortName => 'Name';

  @override
  String get collectionSortRarity => 'Rarity';

  @override
  String get collectionSortMostUsed => 'Most used';

  @override
  String get collectionFilterArchetype => 'Archetype';

  @override
  String get collectionFilterRarity => 'Rarity';

  @override
  String get collectionConnectTitle => 'Sign in to see your Collection';

  @override
  String get collectionConnectBody =>
      'Your Collection is kept with your account. Sign in to see the agents you have saved.';

  @override
  String get collectionConnectCta => 'Sign in';

  @override
  String get collectionEmptyTitle => 'Your collection is empty';

  @override
  String get collectionLoadFailed => 'Your Collection couldn\'t be loaded.';

  @override
  String get collectionEmptyBody =>
      'Save agents you love or publish your own — they\'ll gather here as your roster.';

  @override
  String get collectionEmptyCta => 'Browse Discover';

  @override
  String get collectionNoResultsTitle => 'No agents match these filters';

  @override
  String get collectionNoResultsBody =>
      'Nothing in your collection matches the filters you picked. Clear them to see the full roster.';

  @override
  String get collectionNoResultsCta => 'Clear filters';

  @override
  String get netBannerTitle => 'Wrong network.';

  @override
  String get netBannerBody =>
      'Agent Tale settles credits on Monad. Switch to continue running automations.';

  @override
  String get netBannerCta => 'Switch to Monad';

  @override
  String get netBannerSwitchFailed =>
      'Network not switched. You can switch it in your wallet.';

  @override
  String get settingsToolsetsTitle => 'Toolsets';

  @override
  String get settingsMcpBasesTitle => 'MCP Bases';

  @override
  String get mcpBasesSubtitle =>
      'On-prem MCP endpoints registered for your wallet — one embassy per project.';

  @override
  String get mcpBasesAdd => 'Add MCP Base';

  @override
  String get mcpBasesEmptyTitle => 'No MCP bases yet';

  @override
  String get mcpBasesEmptyMessage =>
      'Register your project\'s on-prem MCP endpoint to make it callable from the platform.';

  @override
  String get mcpBasesErrorTitle => 'Could not load MCP bases';

  @override
  String get mcpBasesErrorMessage =>
      'The registry did not respond — check your connection and try again.';

  @override
  String get mcpBasesFieldName => 'Name';

  @override
  String get mcpBasesFieldMcpUrl =>
      'MCP endpoint URL (e.g. http://host:8090/mcp)';

  @override
  String get mcpBasesFieldBaseUrl => 'Base URL — optional OpenAPI fallback';

  @override
  String get mcpBasesFieldAuthHeader =>
      'Auth header — optional (e.g. Authorization)';

  @override
  String get mcpBasesFieldAuthToken =>
      'Auth token — optional, encrypted at rest';

  @override
  String get mcpBasesRegister => 'Register';

  @override
  String get mcpBasesCreated => 'MCP base registered.';

  @override
  String get mcpBasesCreateFailed =>
      'Could not register the base — check the fields and try again.';

  @override
  String get mcpBasesDeleteTitle => 'Delete MCP base?';

  @override
  String get mcpBasesDeleteMessage =>
      'This removes the registration only — your on-prem server is untouched.';

  @override
  String get mcpBasesDeleteFailed => 'Could not delete the base — try again.';

  @override
  String get mcpBasesCheck => 'Check';

  @override
  String get mcpBasesEdit => 'Edit';

  @override
  String get mcpBasesEditTitle => 'Edit MCP Base';

  @override
  String get mcpBasesUpdated => 'MCP base updated.';

  @override
  String get mcpBasesUpdateFailed =>
      'Could not update the base — check the fields and try again.';

  @override
  String get mcpBasesTokenKeepHint =>
      'Auth token — leave empty to keep the current one';

  @override
  String get mcpBasesCheckFailed =>
      'Liveness check failed — the base did not respond.';

  @override
  String get mcpBasesStatusOnline => 'Online';

  @override
  String get mcpBasesStatusOffline => 'Offline';

  @override
  String get mcpBasesStatusUnknown => 'Unknown';

  @override
  String get mcpBasesLastChecked => 'Last checked';

  @override
  String get mcpBasesNeverChecked => 'Never checked';

  @override
  String get mcpBasesCaseRunsTitle => 'Case Runs';

  @override
  String get mcpBasesCaseRunsNote =>
      'Compare two to five registered bases and get a cross-project analysis computed for you.';

  @override
  String get mcpBasesCaseRunsOpen => 'Open Case Runs →';

  @override
  String get caseRunSheetTitle => 'Case Runs';

  @override
  String get caseRunNotEnoughBasesTitle => 'Two bases needed';

  @override
  String get caseRunNotEnoughBasesMessage =>
      'A case compares projects against each other, so register at least two bases first.';

  @override
  String get caseRunPickCase => 'Comparison';

  @override
  String get caseRunCase1Label => 'Project Diff';

  @override
  String get caseRunCase2Label => 'Endpoint Merge → MCP';

  @override
  String caseRunCredits(int credits) {
    return '$credits credits';
  }

  @override
  String caseRunPickBases(int selected, int max) {
    return 'Bases ($selected of $max)';
  }

  @override
  String caseRunPickBasesHint(int min, int max) {
    return 'Select between $min and $max bases.';
  }

  @override
  String get caseRunAdvanced => 'Advanced input';

  @override
  String get caseRunInputHint =>
      'Leave this empty and the selected bases are introspected for you. Only override it if you need to pass an exact payload.';

  @override
  String get caseRunInputField => 'input_json override';

  @override
  String get caseRunStart => 'Run case';

  @override
  String get caseRunWorking => 'Computing the comparison…';

  @override
  String get caseRunWorkingHint =>
      'This runs on the server and can take a minute.';

  @override
  String get caseRunStartFailed => 'The case run could not be started.';

  @override
  String get caseRunPollTimeout =>
      'This run is still going. Open it again from the history when it settles.';

  @override
  String get caseRunLoadFailed => 'That run could not be loaded.';

  @override
  String get caseRunFailedTitle => 'The run failed';

  @override
  String get caseRunFailedFallback => 'The server did not say why.';

  @override
  String get caseRunNoOutputTitle => 'Nothing to compare';

  @override
  String get caseRunNoOutputMessage =>
      'The run finished without returning any comparable features.';

  @override
  String get caseRunStatusPending => 'Queued';

  @override
  String get caseRunStatusRunning => 'Running';

  @override
  String get caseRunStatusSuccess => 'Done';

  @override
  String get caseRunStatusFailed => 'Failed';

  @override
  String caseRunResultTitle(int caseNo, int id) {
    return 'Case $caseNo · run #$id';
  }

  @override
  String get caseRunSectionCommon => 'Shared by all';

  @override
  String get caseRunSectionCompatible => 'Compatible';

  @override
  String get caseRunSectionIncompatible => 'Incompatible';

  @override
  String get caseRunSectionDifferent => 'Unique to one project';

  @override
  String get caseRunBridgeLabel => 'Bridge';

  @override
  String get caseRunReasonLabel => 'Why not';

  @override
  String get caseRunOwnerLabel => 'Only in';

  @override
  String caseRunMergedEndpoints(int count) {
    return 'Merged endpoints ($count)';
  }

  @override
  String caseRunEndpointSources(String sources) {
    return 'sources: $sources';
  }

  @override
  String caseRunEndpointAuth(String auth) {
    return 'auth: $auth';
  }

  @override
  String caseRunOpportunities(int count) {
    return 'Toolset opportunities ($count)';
  }

  @override
  String caseRunEstTools(int count) {
    return '~$count tools';
  }

  @override
  String get caseRunCovers => 'Covers';

  @override
  String get caseRunCreateToolSet => 'Create ToolSet';

  @override
  String get caseRunAttest => 'Attest on-chain';

  @override
  String get caseRunAttested => 'Attested';

  @override
  String get caseRunAttestNotConfigured =>
      'On-chain attestation isn\'t enabled on this deployment.';

  @override
  String get caseRunAttestFailed => 'The attestation could not be completed.';

  @override
  String get caseRunHistoryTitle => 'Past runs';

  @override
  String get caseRunHistoryEmpty => 'No case runs yet.';

  @override
  String get caseRunHistoryError => 'The run history could not be loaded.';

  @override
  String caseRunHistoryRow(int caseNo, int bases, int credits) {
    return 'Case $caseNo · $bases bases · $credits credits';
  }

  @override
  String get caseRunNewRun => 'New run';

  @override
  String get mcpBaseRunnerLive => 'Runner connected';

  @override
  String get mcpBaseRunnerStale => 'Runner stale';

  @override
  String get mcpBaseRunnerOff => 'No runner';

  @override
  String get mcpBaseRunnerApprovalNote =>
      'Local runs are approved on the operator\'s terminal (TUI) before they ever reach here — this page is read-only for reports.';

  @override
  String get mcpBasesReports => 'Reports';

  @override
  String get mcpBasesAssignments => 'Assignments';

  @override
  String get mcpBasesTools => 'Tools';

  @override
  String get mcpBasesCrossLinkNote =>
      'Looking to import an OpenAPI spec or MCP server as a callable toolset instead? That\'s a different registry.';

  @override
  String get mcpBasesCrossLinkAction => 'Go to MCP Bridge →';

  @override
  String mcpBaseToolsTitle(String baseName) {
    return 'Tools — $baseName';
  }

  @override
  String get mcpBaseToolsEmptyTitle => 'No tools reported';

  @override
  String get mcpBaseToolsEmptyMessage =>
      'This base\'s MCP endpoint returned an empty tool list.';

  @override
  String get mcpBaseToolsErrorMessage =>
      'Could not load tools — check the base\'s mcp_url and try again.';

  @override
  String mcpBaseToolCallTitle(String toolName) {
    return 'Call $toolName';
  }

  @override
  String get mcpBaseToolCallSubmit => 'Call tool';

  @override
  String get mcpBaseToolCallNoArguments => 'This tool takes no arguments.';

  @override
  String get mcpBaseToolCallResultTitle => 'Result';

  @override
  String get mcpBaseToolCallResultError => 'The tool reported an error';

  @override
  String get mcpBaseToolCallErrorTitle =>
      'Tool call failed — check the base\'s connection and try again.';

  @override
  String mcpBaseReportsTitle(String baseName) {
    return 'Reports — $baseName';
  }

  @override
  String get mcpBaseReportsEmptyTitle => 'No delivered reports yet';

  @override
  String get mcpBaseReportsEmptyMessage =>
      'A report appears here once the embassy\'s operator approves it locally and it reaches the platform.';

  @override
  String get mcpBaseReportsErrorMessage =>
      'Could not load reports — check your connection and try again.';

  @override
  String mcpBaseReportDetailTitle(int id) {
    return 'Report #$id';
  }

  @override
  String get mcpBaseReportStatusSuccess => 'Success';

  @override
  String get mcpBaseReportStatusFailed => 'Failed';

  @override
  String get mcpBaseReportApprovedBy => 'Approved by';

  @override
  String get mcpBaseReportReceived => 'Received';

  @override
  String get mcpBaseReportSummary => 'Summary';

  @override
  String mcpBaseReportToolCalls(int count) {
    return 'Tool calls ($count)';
  }

  @override
  String get mcpBaseReportNoToolCalls =>
      'The model produced its summary without calling any tool.';

  @override
  String mcpBaseAssignmentsTitle(String baseName) {
    return 'Assignments — $baseName';
  }

  @override
  String get mcpBaseAssignmentsEmptyTitle => 'No agents assigned';

  @override
  String get mcpBaseAssignmentsEmptyMessage =>
      'Bind an agent to this base so its runner knows what to execute locally.';

  @override
  String get mcpBaseAssignmentsErrorMessage =>
      'Could not load assignments — check your connection and try again.';

  @override
  String get mcpBaseAssignmentAdd => 'Assign agent';

  @override
  String get mcpBaseAssignmentFieldAgentId =>
      'Agent ID — the numeric id from your Library';

  @override
  String get mcpBaseAssignmentFieldSchedule => 'Schedule (cron)';

  @override
  String get mcpBaseAssignmentFieldScheduleHint =>
      'e.g. 0 9 * * * — leave empty for manual trigger only';

  @override
  String get mcpBaseAssignmentCreated => 'Agent assigned.';

  @override
  String get mcpBaseAssignmentCreateFailed =>
      'Could not create the assignment — check the agent id and try again.';

  @override
  String get mcpBaseAssignmentRemoveTitle => 'Remove assignment?';

  @override
  String get mcpBaseAssignmentRemoveMessage =>
      'This only stops future runs — past reports are untouched.';

  @override
  String get mcpBaseAssignmentRemoveFailed =>
      'Could not remove the assignment — try again.';

  @override
  String get mcpBaseAssignmentEnabled => 'Enabled';

  @override
  String get mcpBaseAssignmentDisabled => 'Disabled';

  @override
  String get mcpBaseAssignmentManual => 'Manual trigger only';

  @override
  String mcpBaseAssignmentPromptVersion(int version) {
    return 'prompt v$version';
  }

  @override
  String get notifTitle => 'Notifications';

  @override
  String get notifMarkAllRead => 'Mark all read';

  @override
  String get notifClearAll => 'Clear all';

  @override
  String get notifClear => 'Clear notification';

  @override
  String get notifClearFailed => 'Couldn\'t clear it. Try again.';

  @override
  String get notifPushOffer => 'Get notifications on this device';

  @override
  String get notifConnectPrompt => 'Sign in to see notifications.';

  @override
  String get notifCaughtUp => 'You\'re all caught up.';

  @override
  String get notifTimeNow => 'just now';

  @override
  String notifTimeMinutes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count minutes ago',
      one: '1 minute ago',
    );
    return '$_temp0';
  }

  @override
  String notifTimeHours(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count hours ago',
      one: '1 hour ago',
    );
    return '$_temp0';
  }

  @override
  String notifTimeDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count days ago',
      one: '1 day ago',
    );
    return '$_temp0';
  }

  @override
  String notifTimeMonths(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count months ago',
      one: '1 month ago',
    );
    return '$_temp0';
  }

  @override
  String notifTimeYears(int count) {
    return '${count}y ago';
  }

  @override
  String get notifLoadFailed => 'Notifications couldn\'t be loaded.';

  @override
  String get notifOpenSemantics => 'Open notifications';

  @override
  String notifOpenSemanticsUnread(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Open notifications, $count unread',
      one: 'Open notifications, 1 unread',
    );
    return '$_temp0';
  }

  @override
  String get notifUnreadBadgeOverflow => '9+';

  @override
  String get notifActionApprove => 'Approve';

  @override
  String get notifActionReject => 'Reject';

  @override
  String get notifResolvedApproved => 'Approved';

  @override
  String get notifResolvedRejected => 'Rejected';

  @override
  String get notifResolvedExpired => 'No longer waiting';

  @override
  String get notifActionFailed =>
      'That didn\'t go through. Open the run to decide there.';

  @override
  String get notifActionAlreadyDecided => 'This was already decided.';

  @override
  String get notifActionPanelOff =>
      'Approving from the panel is turned off in Settings.';

  @override
  String get settingsNotifApprovePanelTitle => 'Approve from the panel';

  @override
  String get settingsNotifApprovePanelDesc =>
      'Approve or reject a waiting run right from the notification. Off: open the run to decide.';

  @override
  String get settingsPushSection => 'Browser notifications';

  @override
  String get settingsPushTitle => 'Notifications on this device';

  @override
  String get settingsPushDescOff =>
      'Get a system notification when something needs you, even with the tab closed.';

  @override
  String get settingsPushDescOn =>
      'On for this browser. Notifications arrive even when the tab is closed. If you do not see them, allow notifications for this browser in your computer\'s settings.';

  @override
  String get settingsPushDescLoading => 'Checking this browser…';

  @override
  String get settingsPushDescUnsupported =>
      'This browser can\'t show system notifications here.';

  @override
  String get settingsPushDescBlocked =>
      'Notifications are blocked for this site. Allow them in your browser\'s site settings, then come back.';

  @override
  String get settingsPushFailed =>
      'Couldn\'t turn notifications on. Try again.';

  @override
  String get settingsPushEnable => 'Turn on';

  @override
  String get settingsPushDisable => 'Turn off';

  @override
  String get settingsPushCategoryHint =>
      'Which notifications also reach this device when the tab is closed.';

  @override
  String get settingsPushModeUrgent => 'Urgent only';

  @override
  String get settingsPushModeAll => 'All';

  @override
  String get settingsPushModeOff => 'Off';

  @override
  String settingsPushModeSemantics(String category) {
    return 'Browser notifications for $category';
  }

  @override
  String get themeToggleToLight => 'Switch to light theme';

  @override
  String get themeToggleToDark => 'Switch to dark theme';

  @override
  String get creditsSemantics => 'Credits';

  @override
  String get guildChooseEmblem => 'Choose an emblem';

  @override
  String guildEmblemSemantic(Object p0) {
    return 'Emblem $p0';
  }

  @override
  String get guildNameRequired => 'Give your guild a name first';

  @override
  String get guildCreateError => 'Could not create the guild. Try again.';

  @override
  String get guildTitle => 'Guilds';

  @override
  String get guildCreateTitle => 'Create a Guild';

  @override
  String get guildCreateSubtitle =>
      'Rally a team around a shared automation goal.';

  @override
  String get guildFieldEmblem => 'EMBLEM';

  @override
  String get guildChooseGlyph => 'Choose glyph';

  @override
  String get guildFieldName => 'GUILD NAME';

  @override
  String get guildNamePlaceholder => 'The Backend Brigade';

  @override
  String get guildFieldPurpose => 'PURPOSE';

  @override
  String get guildPurposePlaceholder => 'What does this guild build together?';

  @override
  String get guildFieldSharedAgentSlots => 'SHARED AGENT SLOTS';

  @override
  String get guildSharedAgentSlotsHint => 'Agents that can be shared in';

  @override
  String get guildFieldMemberSlots => 'MEMBER SLOTS';

  @override
  String get guildMemberSlotsHint => 'People that can join';

  @override
  String guildCapacityDecrease(String field) {
    return 'Decrease $field';
  }

  @override
  String guildCapacityIncrease(String field) {
    return 'Increase $field';
  }

  @override
  String get guildCapacityEdit => 'Edit capacity';

  @override
  String get guildCapacityDialogTitle => 'Guild capacity';

  @override
  String get guildCapacityDialogBody =>
      'Limits can never drop below what the guild already holds.';

  @override
  String get guildCapacitySaved => 'Guild capacity updated.';

  @override
  String get guildPublicTitle => 'Public guild';

  @override
  String get guildPublicSubtitle => 'Anyone can discover and request to join';

  @override
  String get guildFounding => 'Founding…';

  @override
  String get guildFound => 'Found Guild';

  @override
  String get guildJoinAuthPrompt => 'Sign in to join a guild';

  @override
  String get guildConnect => 'Connect';

  @override
  String get guildDetailErrorTitle => 'Could not load this guild';

  @override
  String get guildErrorBody => 'The guild registry did not respond. Try again.';

  @override
  String get guildDefaultDescription => 'A guild of automation builders.';

  @override
  String get guildRoundTable => 'Round Table';

  @override
  String get guildJoined => 'Joined';

  @override
  String get guildJoin => 'Join Guild';

  @override
  String get guildStatSynergy => 'Synergy score';

  @override
  String get guildSectionSharedAgents => 'SHARED AGENTS';

  @override
  String get guildNoSharedTitle => 'No shared agents yet';

  @override
  String get guildNoSharedBody => 'Members add agents from their Collection.';

  @override
  String guildAgentSemantic(Object p0) {
    return 'Agent $p0';
  }

  @override
  String get guildSectionMembers => 'MEMBERS';

  @override
  String get guildNoMembersTitle => 'No members yet';

  @override
  String get guildNoMembersBody =>
      'Join as a member to be the first on the roster.';

  @override
  String get guildRoleMember => 'Member';

  @override
  String get guildMemberJoined => 'Member';

  @override
  String get guildMemberJoin => 'Join as Member';

  @override
  String get guildInvite => 'Invite';

  @override
  String get guildInviteDialogTitle => 'Invite people';

  @override
  String get guildInviteDialogBody =>
      'Anyone with this link or code can join as a member. Copy it now: it is shown only once.';

  @override
  String guildInviteValidUntil(Object date) {
    return 'Valid until $date.';
  }

  @override
  String get guildInviteLinkLabel => 'LINK';

  @override
  String get guildInviteCodeLabel => 'CODE';

  @override
  String get guildInviteCopy => 'Copy';

  @override
  String get guildInviteCopied => 'Copied.';

  @override
  String get guildInviteRevoke => 'Revoke all links';

  @override
  String get guildInviteRevoked =>
      'Every invite link for this guild was revoked.';

  @override
  String get guildInviteCreateFailed => 'The invite wasn\'t created.';

  @override
  String get guildJoinWithCode => 'Join with code';

  @override
  String get guildJoinCodeTitle => 'Join with a code';

  @override
  String get guildJoinCodeBody =>
      'Paste the invite code or link you were given.';

  @override
  String get guildJoinCodeHint => 'Code or link';

  @override
  String get guildJoinCodeInvalid => 'That doesn\'t look like an invite code.';

  @override
  String get guildJoinCodeContinue => 'Continue';

  @override
  String get guildInviteEyebrow => 'GUILD INVITE';

  @override
  String guildInviteTitle(Object name) {
    return 'Join $name';
  }

  @override
  String get guildInviteBody =>
      'You join as a member. None of your agents are shared unless you choose to share one later.';

  @override
  String get guildInviteJoinCta => 'Join guild';

  @override
  String guildInviteJoinedToast(Object name) {
    return 'You\'re a member of $name.';
  }

  @override
  String get guildInviteUnusableTitle => 'This invite can\'t be used.';

  @override
  String get guildInviteBackToGuilds => 'Back to Guilds';

  @override
  String guildMemberSemantic(Object p0) {
    return 'Member $p0';
  }

  @override
  String get guildRoomAuthPrompt => 'Sign in to talk to the guild';

  @override
  String get guildRoomNoResponse =>
      'The Round Table did not respond — try again in a moment.';

  @override
  String get guildRoomEmptyTitle => 'No agents in this guild yet';

  @override
  String get guildRoomEmptyBody =>
      'The Round Table opens once the guild has member agents.';

  @override
  String get guildRoleSystem => 'System';

  @override
  String get guildRoomHint =>
      'Ask the team a question, or set a goal — the right agents will weigh in.';

  @override
  String guildRoomHeaderTitle(Object p0) {
    return '$p0 · Round Table';
  }

  @override
  String get guildRoomDirectAt => 'DIRECT AT';

  @override
  String get guildRoomInputHint => 'Message the Round Table…';

  @override
  String get guildRoomThinkingHint => 'The Round Table is thinking…';

  @override
  String get guildCreateAuthPrompt => 'Sign in to create a guild';

  @override
  String get guildEyebrow => 'TEAMS & COMMUNITIES';

  @override
  String get guildCreate => 'Create Guild';

  @override
  String get guildSearchPlaceholder => 'Search guilds by name or description…';

  @override
  String guildSemantic(String name, int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Guild $name, $count members',
      one: 'Guild $name, 1 member',
    );
    return '$_temp0';
  }

  @override
  String guildMembersAgents(Object p0, Object p1) {
    return '$p0 members · $p1 agents';
  }

  @override
  String get guildOpen => 'Open';

  @override
  String get legendSaveFailed => 'Could not save the workflow.';

  @override
  String get legendConflictTitle => 'This Tale changed elsewhere';

  @override
  String get legendConflictBody =>
      'A newer version was saved in another tab or by someone else. Keep your canvas and overwrite it, or load the newer version and drop your changes?';

  @override
  String get legendConflictKeepMine => 'Keep mine';

  @override
  String get legendConflictLoadTheirs => 'Load newer version';

  @override
  String get legendConflictLoaded => 'Loaded the newer version.';

  @override
  String get legendImportedKept =>
      'Imported — your canvas is unchanged. Find the new Tale in your Tales list.';

  @override
  String get legendRunFailedMsg => 'Could not run this workflow.';

  @override
  String get legendRunWorkflowTitle => 'Run workflow';

  @override
  String get legendRunInputHint => 'Input message for this run…';

  @override
  String get legendRunAction => 'Run';

  @override
  String get legendPublishStateFailed => 'Could not update publish state.';

  @override
  String get legendRemove => 'Remove';

  @override
  String get legendAlreadyConnected => 'Already connected';

  @override
  String legendJsonDownloaded(Object p0) {
    return 'Workflow exported as $p0';
  }

  @override
  String get legendReplaceCanvasTitle => 'Replace canvas?';

  @override
  String get legendReplace => 'Replace';

  @override
  String get legendNoSavedWorkflows => 'No saved workflows yet.';

  @override
  String get legendLoadWorkflowTitle => 'Load workflow';

  @override
  String get legendUnsavedWarning =>
      'Unsaved changes on the canvas will be lost.';

  @override
  String get legendVersionHistory => 'Version history';

  @override
  String get legendVersionLoadFailed => 'Could not load that version.';

  @override
  String get legendNeedTwoVersions =>
      'Need at least two saved versions to compare.';

  @override
  String get legendVersionsLoadFailed =>
      'Could not load the selected versions.';

  @override
  String get legendCanvasEmpty => 'Canvas is empty.';

  @override
  String get legendTemplates => 'Templates';

  @override
  String get legendJustNow => 'just now';

  @override
  String get legendHelpAddNode => 'Add a node';

  @override
  String get legendHelpAddNodeDesc => 'Click a type in the left palette';

  @override
  String get legendHelpMoveNode => 'Move a node';

  @override
  String get legendHelpMoveNodeDesc => 'Drag its card anywhere on the canvas';

  @override
  String get legendHelpConnect => 'Connect nodes';

  @override
  String get legendHelpConnectDesc =>
      'Drag from a node\'s output port onto an input port';

  @override
  String get legendHelpSelectConn => 'Select a connection';

  @override
  String get legendHelpSelectConnDesc =>
      'Click near its line — then Delete removes it';

  @override
  String get legendHelpEditNode => 'Edit a node';

  @override
  String get legendHelpEditNodeDesc =>
      'Select it and use the inspector on the right';

  @override
  String get legendHelpPan => 'Pan the canvas';

  @override
  String get legendHelpPanDesc => 'Drag empty space';

  @override
  String get legendZoom => 'Zoom';

  @override
  String get legendZoomDesc =>
      'Mouse wheel, pinch, or the +/− controls in the corner';

  @override
  String get legendHelpDelete => 'Delete selection';

  @override
  String get legendHelpDeleteDesc => 'Press Delete or Backspace';

  @override
  String get legendHelpSaveRun => 'Save & run';

  @override
  String get legendHelpSaveRunDesc =>
      'Save stores a revision; Run executes the workflow';

  @override
  String get legendPublish => 'Publish';

  @override
  String get legendHelpPublishDesc =>
      'Makes the workflow visible in the marketplace';

  @override
  String get legendCanvasHelp => 'Canvas help';

  @override
  String legendLayersCount(Object p0) {
    return 'NODES · $p0';
  }

  @override
  String get legendFindNode => 'Find node';

  @override
  String get legendFindNoMatch => 'No node matches.';

  @override
  String get legendFindShortcut => '/';

  @override
  String get legendMiniMap => 'Map';

  @override
  String get legendMiniMapCollapse => 'Collapse map';

  @override
  String get legendMiniMapExpand => 'Expand map';

  @override
  String get legendShowMiniMap => 'Show mini map';

  @override
  String get legendHideMiniMap => 'Hide mini map';

  @override
  String get legendShowAgentAvatars => 'Show agent avatars';

  @override
  String get legendHideAgentAvatars => 'Hide agent avatars';

  @override
  String get legendAgentField => 'Agent';

  @override
  String get legendAgentNone => 'No agent chosen';

  @override
  String get legendAgentChoose => 'Choose agent';

  @override
  String get legendAgentChange => 'Change';

  @override
  String get legendAgentClear => 'Remove agent';

  @override
  String legendAgentIdLabel(String id) {
    return 'Agent #$id';
  }

  @override
  String get legendAgentIdHint => 'Agent id, e.g. 42';

  @override
  String get legendAgentPickerTitle => 'Choose an agent';

  @override
  String get legendAgentPickerMine => 'My agents';

  @override
  String get legendAgentPickerDiscover => 'Discover';

  @override
  String get legendAgentPickerSearch => 'Search agents';

  @override
  String get legendAgentPickerLoading => 'Loading agents';

  @override
  String get legendAgentPickerFailed => 'Couldn\'t load agents. Try again.';

  @override
  String get legendAgentPickerMineEmpty =>
      'Your Collection has no agents yet. Look in Discover.';

  @override
  String get legendAgentPickerNoResults => 'No agents match.';

  @override
  String legendAgentPickerChoose(String name) {
    return 'Choose $name';
  }

  @override
  String get legendHelpFind => 'Find node';

  @override
  String get legendHelpFindDesc =>
      'Ctrl+F or / opens the node list with a search. Arrow keys move, Enter jumps to the node, Esc closes.';

  @override
  String get legendHelpTidy => 'Tidy up';

  @override
  String get legendHelpTidyDesc =>
      'Ctrl+Shift+L lines the nodes up left to right. Ctrl+Z puts them back.';

  @override
  String get legendHelpMiniMap => 'Mini map';

  @override
  String get legendHelpMiniMapDesc =>
      'Click or drag in the map (bottom right) to move the view. Turn it off from the … menu.';

  @override
  String get legendCloseLayers => 'Close layers';

  @override
  String get legendHelpSelect => 'Select several';

  @override
  String get legendHelpSelectDesc =>
      'Shift+click adds a node to the selection. Shift+drag on the empty canvas draws a selection box. Ctrl+A selects every node.';

  @override
  String get legendHelpGroup => 'Group';

  @override
  String get legendHelpGroupDesc =>
      'Ctrl+G puts the selected nodes in a group, Ctrl+Shift+G ungroups them. The arrow on a group collapses it; drag its title to move it.';

  @override
  String get legendGroupDefaultPrefix => 'Group';

  @override
  String get legendGroupAction => 'Group';

  @override
  String get legendUngroupAction => 'Ungroup';

  @override
  String get legendAlignAction => 'Align';

  @override
  String get legendDeleteAction => 'Delete';

  @override
  String get legendLabelEdgeAction => 'Label edge';

  @override
  String get legendSplitAction => 'Split';

  @override
  String get legendSelectionBar => 'Selection actions';

  @override
  String get legendRenameGroup => 'Rename group';

  @override
  String get legendGroupNameHint => 'Group name';

  @override
  String get legendCollapseGroup => 'Collapse group';

  @override
  String get legendExpandGroup => 'Expand group';

  @override
  String get legendEdgeLabelHint => 'Label, e.g. true';

  @override
  String get legendAddTab => 'Add';

  @override
  String get legendNodesTab => 'Nodes';

  @override
  String get legendShowSidePanel => 'Show panel';

  @override
  String get legendHideSidePanel => 'Hide panel';

  @override
  String get legendSectionStart => 'Start';

  @override
  String get legendSectionThink => 'Think';

  @override
  String get legendSectionDecide => 'Decide';

  @override
  String get legendSectionAct => 'Act';

  @override
  String get legendSectionShape => 'Shape';

  @override
  String get legendUngrouped => 'Not in a group';

  @override
  String legendNodesSelected(int count) {
    return '$count nodes selected';
  }

  @override
  String legendGroupSummary(Object title, int count) {
    return '$title · $count nodes';
  }

  @override
  String get legendWordmark => 'LEGEND';

  @override
  String get legendUndo => 'Undo last change';

  @override
  String get legendRedo => 'Redo';

  @override
  String get legendHideGrid => 'Hide grid';

  @override
  String get legendShowGrid => 'Show grid';

  @override
  String get legendDisableSnap => 'Disable snap-to-grid';

  @override
  String get legendSnapToGrid => 'Snap to grid';

  @override
  String get legendHideLayers => 'Hide layers panel';

  @override
  String get legendShowLayers => 'Show layers panel';

  @override
  String get legendMoreActions => 'More actions';

  @override
  String get legendNew => 'New';

  @override
  String get legendNewTooltip => 'Start a new blank workflow';

  @override
  String get legendPublishTooltip =>
      'Publish this workflow so others can use it';

  @override
  String get legendImport => 'Import';

  @override
  String get legendHelp => 'Help';

  @override
  String get legendRunTooltip => 'Run this workflow now';

  @override
  String get legendExecute => 'Execute';

  @override
  String get legendCompareVersions => 'Compare versions';

  @override
  String get legendPickTwoVersions => 'Pick two versions to compare.';

  @override
  String get legendCompare => 'Compare';

  @override
  String get legendNoDiff =>
      'No structural differences between these versions.';

  @override
  String get legendSaving => 'Saving…';

  @override
  String get legendPaletteTrigger => 'Trigger';

  @override
  String get legendPaletteAgent => 'Agent';

  @override
  String get legendPaletteCondition => 'Condition';

  @override
  String get legendPaletteCheck => 'Check';

  @override
  String get legendPaletteLore => 'Lore';

  @override
  String get legendPalettePrompt => 'Prompt';

  @override
  String get legendCatalogUnavailable =>
      'The component catalog could not be loaded, so only the core nodes are listed.';

  @override
  String get legendCatalogRetry => 'Retry';

  @override
  String get legendPaletteSearchHint => 'Search nodes';

  @override
  String get legendPaletteCategoryFlow => 'Flow';

  @override
  String get legendPaletteCategoryLogic => 'Logic';

  @override
  String get legendPaletteCategoryIntegration => 'Integration';

  @override
  String get legendPaletteCategoryText => 'Text';

  @override
  String get legendCatalogUnknown =>
      'This component is not in the catalog the server sent, so it cannot be edited here. Its settings are kept as they are.';

  @override
  String get legendCatalogRequired => 'required';

  @override
  String get legendImportedOriginalTitle => 'Imported node';

  @override
  String get legendImportedOriginalBody =>
      'No Legend component matches this node yet, so it passes its input through. What the export said is kept here.';

  @override
  String get legendImportedSource => 'Source';

  @override
  String get legendImportedType => 'Original type';

  @override
  String get legendImportedVersion => 'Version';

  @override
  String get legendImportedParams => 'Settings';

  @override
  String get legendImportedSecrets => 'Credentials (not imported)';

  @override
  String get legendImportedTruncated => 'The settings were too large to keep.';

  @override
  String get legendForeignSourceTitle => 'Component source';

  @override
  String get legendCredentialsNone => 'This component has no secret fields.';

  @override
  String get legendCredentialsPick =>
      'Pick which of your stored credentials fills each secret field. A workflow keeps only the name.';

  @override
  String get legendCredentialUnset => 'None chosen';

  @override
  String legendCredentialMissing(String name) {
    return '$name (not in your credentials)';
  }

  @override
  String get legendCredentialAdd => 'Add credential';

  @override
  String get legendCredentialDialogTitle => 'Add a credential';

  @override
  String get legendCredentialName => 'Name';

  @override
  String get legendCredentialNameHelp =>
      'Letters, digits, _ . or -. Workflows store this name, never the value.';

  @override
  String get legendCredentialValue => 'Value';

  @override
  String get legendCredentialValueHelp =>
      'Stored encrypted under your wallet. It cannot be read back.';

  @override
  String get legendCredentialsLoadFailed => 'Could not load your credentials.';

  @override
  String get legendCredentialSaveFailed => 'Could not save the credential.';

  @override
  String get legendPaletteExpand => 'Expand palette';

  @override
  String get legendPaletteCollapse => 'Collapse palette';

  @override
  String get legendPaletteNoResults => 'No matching nodes';

  @override
  String get legendPaletteDragHint => 'Drag onto the canvas or tap to add';

  @override
  String get legendReleaseHint => 'Release on an input port to connect';

  @override
  String get legendZoomIn => 'Zoom in';

  @override
  String get legendZoomOut => 'Zoom out';

  @override
  String get legendFitToCanvas => 'Fit to canvas';

  @override
  String get legendInspectorEmpty =>
      'Select a node to inspect its configuration.';

  @override
  String get legendNodeInspector => 'NODE INSPECTOR';

  @override
  String get legendFieldLabel => 'LABEL';

  @override
  String get legendVariableRef => 'VARIABLE REF';

  @override
  String get legendLlmProvider => 'LLM PROVIDER';

  @override
  String get legendModelTier => 'MODEL TIER';

  @override
  String get legendMcpToolsets => 'MCP TOOLSETS';

  @override
  String get legendLoreSlug => 'LORE SLUG';

  @override
  String get legendLoreTopK => 'TOP-K';

  @override
  String get legendConditionRules => 'RULES';

  @override
  String get legendAddRule => 'Add rule';

  @override
  String get legendRemoveRule => 'Remove rule';

  @override
  String get legendRuleFieldHint => 'input or a node output reference';

  @override
  String get legendRuleValueHint => 'value';

  @override
  String get legendDeleteNode => 'Delete node';

  @override
  String get legendEdgeInspector => 'CONNECTION';

  @override
  String get legendAddCondition => 'Add condition';

  @override
  String get legendDeleteConnection => 'Delete connection';

  @override
  String get legendCanvasHint =>
      'Drag node headers to reposition. Drag from a port to draw a typed edge.';

  @override
  String get legendWorkflowPublished => 'Workflow published';

  @override
  String get legendPublicBadge => 'PUBLIC';

  @override
  String get legendPublishedBody =>
      'Anyone can now import or fork it from Workflows.';

  @override
  String get legendView => 'View';

  @override
  String get legendImportFailed => 'Import failed';

  @override
  String get legendImportWorkflowTitle => 'Import workflow';

  @override
  String get legendPasteJson => 'PASTE EXPORT';

  @override
  String get legendPasteSample => 'Paste sample';

  @override
  String get legendDropFile => 'Drop an export file, or browse';

  @override
  String get legendAnalyzing => 'Analyzing…';

  @override
  String get legendAnalyze => 'Analyze';

  @override
  String get legendPublishDialogTitle => 'Publish workflow';

  @override
  String get legendPublishDialogUpdateTitle => 'Update published workflow';

  @override
  String get legendPublishLivePill => 'This workflow is public.';

  @override
  String get legendPublishNameLabel => 'Workflow name';

  @override
  String get legendPublishNameHint => 'Name your workflow';

  @override
  String get legendPublishDescLabel => 'Short description';

  @override
  String get legendPublishDescHint =>
      'What does this workflow do? One or two lines.';

  @override
  String get legendPublishOptional => 'optional';

  @override
  String get commonRequiredMark => '*';

  @override
  String legendPublishDescCounter(Object p0, Object p1) {
    return '$p0 / $p1';
  }

  @override
  String get legendPublishVisibilityLabel => 'Visibility';

  @override
  String get legendPublishPublic => 'Public';

  @override
  String get legendPublishPublicDesc =>
      'Anyone can discover, run and fork it from Discover.';

  @override
  String get legendPublishPrivate => 'Private';

  @override
  String get legendPublishPrivateDesc =>
      'Only you can see it. It disappears from Discover.';

  @override
  String get legendPublishPreview => 'PREVIEW';

  @override
  String legendPublishSummary(Object p0, Object p1, Object p2) {
    return '$p0 nodes · $p1 connections · $p2 agents';
  }

  @override
  String get legendPublishCta => 'Publish';

  @override
  String get legendPublishUpdateCta => 'Update';

  @override
  String get legendPublishUnpublish => 'Unpublish';

  @override
  String get legendPublishing => 'Publishing…';

  @override
  String get legendPublishUpdating => 'Updating…';

  @override
  String get legendPublishNameRequired => 'Name is required';

  @override
  String get legendPublishNameTooShort => 'Name must be at least 3 characters';

  @override
  String legendPublishDoneTitle(Object p0) {
    return '$p0 is live';
  }

  @override
  String get legendPublishDoneBody =>
      'It\'s now discoverable in the Workflows tab. Share it, or keep building.';

  @override
  String get legendPublishDoneBack => 'Back to editor';

  @override
  String get legendPublishDoneView => 'View in Workflows';

  @override
  String get legendUnpublishedTitle => 'Workflow unpublished';

  @override
  String get legendUnpublishedBody =>
      'It\'s private again and no longer listed in Discover.';

  @override
  String get legendBrowseFile => 'Browse files';

  @override
  String get legendDropFileHere => 'Drop the file to load it';

  @override
  String get legendReadingFile => 'Reading file…';

  @override
  String get legendRemoveFile => 'Remove file';

  @override
  String get legendFileWrongType =>
      'That file type is not supported. Use the .json export (Dify: .yml or .json) and try again.';

  @override
  String get legendFileTooLarge =>
      'That file is larger than 2 MB. Workflow exports are usually a few hundred KB — check you picked the right file.';

  @override
  String get legendFileEmpty => 'That file is empty.';

  @override
  String get legendFileMalformed =>
      'That file is not valid JSON. It may be truncated or from a different tool.';

  @override
  String get legendNeedWorkflowHint => 'Add a workflow to analyze';

  @override
  String get legendNeedAnalyzeHint => 'Run analyze first';

  @override
  String get legendImportAuthTitle => 'Sign in to import';

  @override
  String get legendImportAuthBody =>
      'Importing saves the workflow to your account, so you need to be signed in.';

  @override
  String get legendImportAuthCta => 'Sign in';

  @override
  String get legendFlowiseDesc => 'Flowise chatflow';

  @override
  String get legendLangflowDesc => 'Langflow graph';

  @override
  String get legendDifyDesc => 'Dify workflow';

  @override
  String legendImportCanvasNodes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count nodes on the canvas',
      one: '1 node on the canvas',
    );
    return '$_temp0';
  }

  @override
  String legendImportSource(String source) {
    return 'Source · $source';
  }

  @override
  String get legendImportGroupTranslated => 'Translated';

  @override
  String get legendImportGroupMapped => 'Mapped';

  @override
  String get legendImportGroupBind => 'Connect by hand';

  @override
  String get legendImportGroupUnsupported => 'Not supported';

  @override
  String get legendImportGroupTranslatedHint => 'Runs the same way in Legend.';

  @override
  String get legendImportGroupMappedHint =>
      'Became the closest Legend node. Check the note on each one.';

  @override
  String get legendImportGroupBindHint =>
      'Placeholders. Connect a toolset or a Lore to make them run.';

  @override
  String get legendImportGroupUnsupportedHint =>
      'Placeholders that pass their input through. Edges around them are kept.';

  @override
  String legendImportFoldedInto(String node) {
    return 'Folded into $node';
  }

  @override
  String legendImportGroupCount(String title, int count) {
    return '$title · $count';
  }

  @override
  String get legendImportReview => 'review';

  @override
  String get legendImportSecretsTitle => 'Credentials to add';

  @override
  String get legendImportSecretsBody =>
      'Credentials are never imported. Add these before you run the workflow:';

  @override
  String legendImportVariables(String names) {
    return 'Workflow inputs: $names';
  }

  @override
  String missionSteps(Object p0, Object p1) {
    return '$p0/$p1 steps';
  }

  @override
  String missionDetailAwaiting(Object p0) {
    return 'Awaiting your approval · $p0';
  }

  @override
  String get missionStatusAwaiting => 'Awaiting';

  @override
  String get missionActionReview => 'Review';

  @override
  String missionDetailCompleted(Object p0, Object p1) {
    return 'Completed · $p0 · $p1⚡';
  }

  @override
  String get missionStatusDone => 'Done';

  @override
  String get missionActionView => 'View';

  @override
  String missionDetailFailedMsg(Object p0) {
    return 'Failed · $p0';
  }

  @override
  String missionDetailFailed(Object p0) {
    return 'Failed · $p0';
  }

  @override
  String get missionStatusError => 'Error';

  @override
  String get missionActionRetry => 'Retry';

  @override
  String get missionNoRuns => 'No runs yet';

  @override
  String get missionEmptyBody =>
      'Execute a Legend workflow to see its run here.';

  @override
  String get missionOpenLegend => 'Open Legend';

  @override
  String get missionEyebrow => 'YOUR MISSIONS';

  @override
  String get missionTitle => 'Tale';

  @override
  String get missionSynced => 'Synced';

  @override
  String get missionNewMission => 'New mission';

  @override
  String missionSemantic(Object p0, Object p1) {
    return 'Mission $p0, $p1';
  }

  @override
  String get comingSoonLabel => 'Coming soon';

  @override
  String get profileFollowAuthPrompt => 'Sign in to follow creators';

  @override
  String get profileConnect => 'Connect';

  @override
  String get profileFollowError => 'Could not update follow state — try again.';

  @override
  String get profileErrorTitle => 'This creator has no profile yet';

  @override
  String get profileErrorBody =>
      'The profile could not be loaded — the wallet may be unknown.';

  @override
  String get profilePublishedAgents => 'PUBLISHED AGENTS';

  @override
  String get profileNoAgentsTitle => 'No published agents yet';

  @override
  String get profileNoAgentsBody =>
      'When this creator publishes agents they will show up here.';

  @override
  String get profileFollowing => 'Following';

  @override
  String get profileFollow => 'Follow';

  @override
  String profileAgentSemantic(Object p0, Object p1) {
    return 'Agent $p0, $p1';
  }

  @override
  String get reflexKicker => 'AUTOMATIONS';

  @override
  String get reflexTitle => 'Reflexes';

  @override
  String get reflexSubtitle => 'Always-on automations that react on their own.';

  @override
  String get reflexNewButton => 'New Reflex';

  @override
  String get reflexStatusPaused => 'Paused';

  @override
  String get reflexStatusFiring => 'Firing';

  @override
  String get reflexStatusIdle => 'Idle';

  @override
  String get reflexStatusArmed => 'Armed';

  @override
  String reflexCardSemantic(Object p0) {
    return 'Reflex $p0';
  }

  @override
  String reflexFireCount(Object p0) {
    return '× $p0';
  }

  @override
  String reflexArmSemantic(Object p0) {
    return 'Arm $p0';
  }

  @override
  String get reflexBackToReflexes => 'Back to Reflexes';

  @override
  String get reflexArmedPill => 'ARMED';

  @override
  String get reflexDryRun => 'Dry run';

  @override
  String reflexNodeSemantic(Object p0, Object p1) {
    return '$p0 node $p1';
  }

  @override
  String get reflexSectionSource => 'SOURCE';

  @override
  String get reflexEventFilter => 'EVENT FILTER';

  @override
  String get reflexSigningSecret => 'SIGNING SECRET';

  @override
  String get reflexContextReads => 'CONTEXT READS';

  @override
  String get reflexAddRead => 'Add a read';

  @override
  String get reflexSectionDecision => 'DECISION';

  @override
  String get reflexModel => 'MODEL';

  @override
  String get reflexCondition => 'CONDITION';

  @override
  String get reflexBranchTrue => 'true → Reaction';

  @override
  String get reflexBranchFalse => 'false → Stop';

  @override
  String get reflexGuardrails => 'GUARDRAILS';

  @override
  String get reflexRefractoryTitle => 'Refractory period';

  @override
  String get reflexRefractorySub => 'Cooldown before it can re-fire';

  @override
  String get reflexApprovalTitle => 'Requires human approval';

  @override
  String get reflexApprovalSub => 'Pause & wait before reacting';

  @override
  String get reflexRequiresApproval => 'Requires approval';

  @override
  String get reflexSectionAction => 'ACTION';

  @override
  String get reflexSectionTarget => 'TARGET';

  @override
  String get reflexOnFailure => 'ON FAILURE';

  @override
  String get reflexRetryTitle => 'Retry policy';

  @override
  String get reflexRetrySub => 'Exponential backoff';

  @override
  String get reflexDecreaseRefractory => 'Decrease refractory period';

  @override
  String get reflexIncreaseRefractory => 'Increase refractory period';

  @override
  String get reflexNextEligible => 'next eligible in ';

  @override
  String get reflexFiringHistory => 'FIRING HISTORY';

  @override
  String get reflexDecisionLabel => 'Decision';

  @override
  String get reflexReactionLabel => 'Reaction';

  @override
  String get reflexPerStageDuration => 'PER-STAGE DURATION';

  @override
  String get reflexLatencyNote =>
      'Cognition dominates latency — most credits spent here.';

  @override
  String get settingsAccount => 'ACCOUNT';

  @override
  String get settingsTitle => 'Settings';

  @override
  String get settingsTheme => 'Theme';

  @override
  String get settingsThemeSubtitle =>
      'Every look is first-class. Choose one, or follow your system.';

  @override
  String get settingsThemeMidnight => 'Midnight';

  @override
  String get settingsThemeDark => 'Dark';

  @override
  String get settingsThemeLight => 'Light';

  @override
  String get settingsThemeSystem => 'System';

  @override
  String get settingsApiKeys => 'API Keys';

  @override
  String get settingsNewKey => 'New key';

  @override
  String get settingsKeyWarnPre => 'A key\'s secret is shown ';

  @override
  String get settingsKeyWarnOnce => 'once';

  @override
  String get settingsNoApiKeys => 'No API keys yet.';

  @override
  String get settingsRevokeKeyTitle => 'Revoke this API key?';

  @override
  String settingsRevokeKeyBody(String name) {
    return 'Every app using “$name” stops working right away. This cannot be undone.';
  }

  @override
  String get settingsRevokeKeyConfirm => 'Revoke key';

  @override
  String settingsRevokeKeyDone(String name) {
    return '“$name” was revoked.';
  }

  @override
  String get settingsRevokeKeyFailed =>
      'The key could not be revoked. Try again.';

  @override
  String get settingsConnectWalletKeys => 'Sign in to create API keys.';

  @override
  String get settingsErrKeyName => 'Give the key a name.';

  @override
  String get settingsErrKeyScope => 'Pick at least one scope.';

  @override
  String get settingsErrKeyCreate => 'Could not create the key — try again.';

  @override
  String get settingsNewApiKeyTitle => 'New API key';

  @override
  String get settingsKeyNameLabel => 'Key name';

  @override
  String get settingsFieldName => 'Name';

  @override
  String get settingsScopes => 'SCOPES';

  @override
  String get settingsCreateKey => 'Create key';

  @override
  String get settingsCopyKeyTitle => 'Copy your key now';

  @override
  String get settingsCopyTooltip => 'Copy';

  @override
  String get settingsKeyCopied => 'Key copied to clipboard.';

  @override
  String get settingsDone => 'Done';

  @override
  String get settingsRevoke => 'Revoke';

  @override
  String settingsLastUsed(String date) {
    return 'last used $date';
  }

  @override
  String get settingsEnterSpecUrl =>
      'Enter the full http(s) URL of an OpenAPI spec first.';

  @override
  String settingsImportSuccess(String name, int count) {
    return 'Imported \"$name\" — $count tools generated';
  }

  @override
  String get settingsImportFailed => 'Import failed.';

  @override
  String get settingsImporting => 'Importing…';

  @override
  String get settingsImportGenerate => 'Import & generate tools';

  @override
  String get toolsetImportModeOpenapi => 'OpenAPI spec';

  @override
  String get toolsetImportModeMcp => 'MCP server';

  @override
  String get toolsetImportModeLore => 'Lore';

  @override
  String get toolsetImportMcpBaseCrossLinkNote =>
      'Looking to register an on-prem MCP endpoint (an embassy) instead? That\'s a different registry.';

  @override
  String get toolsetImportMcpBaseCrossLinkAction => 'Go to MCP Bases →';

  @override
  String get toolsetImportOpenapiNoPreviewNotice =>
      'There\'s no preview here — importing commits immediately. Tools that require a header or cookie parameter are skipped automatically and listed below.';

  @override
  String get toolsetImportLoreSlug => 'Knowledge base';

  @override
  String get toolsetImportLoreHint =>
      'Pick a Knowledge Base to expose as search_lore + list_documents tools';

  @override
  String get toolsetImportLoreName => 'Toolset name — optional';

  @override
  String get toolsetImportLoreSubmit => 'Register Lore toolset';

  @override
  String get toolsetImportLoreNoBases =>
      'No Lore knowledge bases yet — create one under Lore first.';

  @override
  String get toolsetImportSpecUrl => 'OpenAPI spec URL';

  @override
  String get toolsetImportMcpPasteConfig => 'Paste .mcp.json';

  @override
  String get toolsetImportMcpConfigDialogTitle => 'Paste a .mcp.json config';

  @override
  String get toolsetImportMcpConfigFieldHint =>
      'Paste the contents of a .mcp.json file, or just its \"mcpServers\" object';

  @override
  String get toolsetImportMcpConfigParse => 'Parse';

  @override
  String get toolsetImportMcpConfigInvalidJson =>
      'That doesn\'t look like valid JSON.';

  @override
  String get toolsetImportMcpConfigNoEntries =>
      'No server entries found in that JSON.';

  @override
  String toolsetImportMcpConfigImportSelected(int count) {
    return 'Import selected ($count)';
  }

  @override
  String get toolsetImportMcpConfigDone => 'Done';

  @override
  String get toolsetImportMcpConfigResultSuccess => '✓ Imported';

  @override
  String toolsetImportMcpConfigResultFailed(String error) {
    return '✗ $error';
  }

  @override
  String toolsetImportMcpConfigUnsupportedCommand(String command) {
    return 'Command not supported: $command. Only npx, uvx and deno can run published packages.';
  }

  @override
  String get toolsetImportMcpConfigUnsupportedNoUrl =>
      'No usable URL or command found in this entry.';

  @override
  String toolsetImportMcpConfigDetectedUrl(String url) {
    return 'Underlying URL in the arguments: $url';
  }

  @override
  String get toolsetImportMcpConfigExtraHeadersIgnored =>
      'This entry has more than one header — only the first is used.';

  @override
  String get toolsetImportMcpConfigPlaceholderValue =>
      'The header value is an environment-variable reference, not a real secret — enter it yourself after filling the form.';

  @override
  String toolsetImportMcpConfigFilledSuccess(String key) {
    return 'Filled in from \"$key\".';
  }

  @override
  String get toolsetImportMcpName => 'Toolset name';

  @override
  String get toolsetImportMcpUrl => 'MCP endpoint URL';

  @override
  String get toolsetImportMcpUrlHint => 'https://mcp.example.com/mcp';

  @override
  String get toolsetImportMcpServerType => 'Server type';

  @override
  String get toolsetImportMcpTransportRemote => 'Remote URL';

  @override
  String get toolsetImportMcpTransportLocal => 'Local command';

  @override
  String get toolsetImportMcpCommand => 'Command';

  @override
  String get toolsetImportMcpCommandHelper =>
      'npx, uvx or deno — and only a package an administrator has approved';

  @override
  String toolsetImportMcpCommandInvalid(String command) {
    return 'Command not supported: $command. Only npx, uvx and deno can run published packages.';
  }

  @override
  String get toolsetImportMcpLocalNotice =>
      'The server runs in an isolated sandbox on the platform, and only a package an administrator has approved at an exact version can run. Credentials go in the environment variables below, not in an auth header.';

  @override
  String get toolsetImportMcpArgs => 'Arguments';

  @override
  String get toolsetImportMcpArgsHint =>
      'One per row, in order — e.g. -y, mcp-remote, https://mcp.example.com/mcp';

  @override
  String get toolsetImportMcpArgAdd => 'Add argument';

  @override
  String toolsetImportMcpArgLabel(int index) {
    return 'Argument $index';
  }

  @override
  String get toolsetImportMcpArgRemove => 'Remove argument';

  @override
  String get toolsetImportMcpArgMoveUp => 'Move argument up';

  @override
  String get toolsetImportMcpArgMoveDown => 'Move argument down';

  @override
  String get toolsetImportMcpEnv => 'Environment variables';

  @override
  String get toolsetImportMcpEnvAdd => 'Add variable';

  @override
  String get toolsetImportMcpEnvKey => 'Name';

  @override
  String get toolsetImportMcpEnvValue => 'Value';

  @override
  String get toolsetImportMcpEnvRemove => 'Remove variable';

  @override
  String toolsetImportMcpConfigLocalCommand(String command) {
    return 'Local command: $command';
  }

  @override
  String toolsetImportMcpConfigEnvCount(int count) {
    return '$count environment variable(s) carried over.';
  }

  @override
  String get toolsetImportMcpAuthParam => 'Auth header — optional';

  @override
  String get toolsetImportMcpAuthParamHint => 'Authorization';

  @override
  String get toolsetImportMcpAuthToken =>
      'Auth token — optional, sent verbatim (add the \"Bearer \" prefix yourself)';

  @override
  String get toolsetImportAuthMode => 'Authentication';

  @override
  String get toolsetImportAuthNone => 'None';

  @override
  String get toolsetImportAuthToken => 'Bearer / API key';

  @override
  String get toolsetImportAuthOauth => 'OAuth (refresh token)';

  @override
  String get toolsetImportOauthTokenEndpoint => 'Token endpoint';

  @override
  String get toolsetImportOauthTokenEndpointHint =>
      'https://provider.example/oauth/token';

  @override
  String get toolsetImportOauthHelper =>
      'Service-to-service only: paste credentials you already hold. No browser sign-in step is performed.';

  @override
  String get toolsetImportOauthNotConnectHeading =>
      'This isn\'t a \"Connect\" button.';

  @override
  String get toolsetImportOauthNotConnectBody =>
      'Agent Tale only supports the non-interactive refresh-token grant — there\'s no browser consent screen. Get these four values from your provider\'s developer console.';

  @override
  String get toolsetImportMcpPreviewOauthHint =>
      'Preview also validates these credentials against the token endpoint before anything is saved.';

  @override
  String get toolsetImportOauthClientId => 'Client ID';

  @override
  String get toolsetImportOauthClientSecret =>
      'Client secret — optional for public clients';

  @override
  String get toolsetImportOauthRefreshToken => 'Refresh token';

  @override
  String get toolsetImportMcpSubmit => 'Register MCP server';

  @override
  String get toolsetImportMcpFailed => 'Could not register the MCP server.';

  @override
  String get toolsetImportStdioChecking =>
      'Checking the approved package list…';

  @override
  String get toolsetImportStdioResolveFailed =>
      'Could not check the approved package list. Try again.';

  @override
  String toolsetImportStdioPending(String package, String version) {
    return '$package $version is not approved yet.';
  }

  @override
  String toolsetImportStdioUnsupported(String reason) {
    return 'Can\'t run this entry: $reason';
  }

  @override
  String get toolsetImportStdioRejected =>
      'An administrator rejected this package version.';

  @override
  String get toolsetImportStdioRequest => 'Request approval';

  @override
  String get toolsetImportStdioRequested =>
      'Approval requested — an administrator will review it.';

  @override
  String get toolsetImportStdioRequestFailed =>
      'Could not send the approval request.';

  @override
  String toolsetImportStdioPinned(String version) {
    return 'Will run $version, the version pinned by the approved list.';
  }

  @override
  String toolsetImportStdioApprovedVersions(String versions) {
    return 'Approved versions: $versions';
  }

  @override
  String toolsetImportStdioEnvRequired(String keys) {
    return 'Fill in the environment variables this package needs: $keys';
  }

  @override
  String get toolsetImportMcpConfigStdioDisabled =>
      'Local commands are not enabled on this server.';

  @override
  String get toolsetImportMcpConfigEnvNeeded =>
      'Enter a value for each variable before importing.';

  @override
  String get stdioPkgTab => 'Local Command Packages';

  @override
  String get embassyTabPolicies => 'Policies';

  @override
  String get embassyLoadMore => 'Load more';

  @override
  String get embassyPendingOnChain =>
      'Sent — pending on chain. It will show here once the transaction is confirmed.';

  @override
  String get embassySendTitle => 'Send a tool call';

  @override
  String get embassyNoSendablePeers =>
      'No active outbound link yet. Propose one under Links; once the other node accepts it, it appears here.';

  @override
  String get embassyPeerLabel => 'Remote node';

  @override
  String get embassyToolLabel => 'Tool';

  @override
  String get embassyToolInvalid => 'Pick a tool in the form toolset/tool.';

  @override
  String get embassyArgsLabel => 'Arguments (JSON)';

  @override
  String get embassyArgsNotJson => 'This isn\'t valid JSON.';

  @override
  String get embassyArgsNotObject => 'Arguments must be a JSON object.';

  @override
  String get embassySendAction => 'Send job';

  @override
  String get embassyJobSubmitted => 'Job submitted.';

  @override
  String get embassyHistoryTitle => 'Sent tool calls';

  @override
  String get embassyResultOk => 'Completed successfully';

  @override
  String embassyResultFailed(String error) {
    return 'The tool reported an error: $error';
  }

  @override
  String get embassyResultShredded =>
      'The result was deleted after its retention period.';

  @override
  String get embassyResultLoading => 'Loading result…';

  @override
  String get embassyCancelJob => 'Cancel job';

  @override
  String get embassyJobCancelled => 'Job cancelled.';

  @override
  String get embassyJobStateSubmitted => 'Submitted';

  @override
  String get embassyJobStateCreating => 'Creating';

  @override
  String get embassyJobStateOpen => 'Open';

  @override
  String get embassyJobStateReceived => 'Received';

  @override
  String get embassyJobStateWaitingApproval => 'Waiting approval';

  @override
  String get embassyJobStateAccepted => 'Accepted';

  @override
  String get embassyJobStateRunning => 'Running';

  @override
  String get embassyJobStateCompleted => 'Completed';

  @override
  String get embassyJobStateRejected => 'Rejected';

  @override
  String get embassyJobStateCancelled => 'Cancelled';

  @override
  String get embassyJobStateExpired => 'Expired';

  @override
  String get embassyJobStateFailed => 'Failed';

  @override
  String get embassyReason0 => 'Unspecified';

  @override
  String get embassyReason1 => 'Policy or scope';

  @override
  String get embassyReason2 => 'Rate or quota';

  @override
  String get embassyReason3 => 'Size';

  @override
  String get embassyReason4 => 'Link';

  @override
  String get embassyReason5 => 'Officer decision';

  @override
  String get embassyReason6 => 'Key revoked';

  @override
  String get embassyReason7 => 'Blob fetch or hash';

  @override
  String get embassyReason8 => 'Duplicate blob';

  @override
  String get embassyInboxEmpty => 'Nothing is waiting for approval.';

  @override
  String get embassyApprove => 'Approve';

  @override
  String get embassyReject => 'Reject';

  @override
  String get embassyLinksEmpty => 'No links yet.';

  @override
  String get embassyLinkAccept => 'Accept';

  @override
  String get embassyLinkCounter => 'Counter-offer';

  @override
  String get embassyLinkAcceptCounter => 'Accept counter-offer';

  @override
  String get embassyLinkReject => 'Reject';

  @override
  String get embassyLinkRevoke => 'Revoke';

  @override
  String get embassyLinkGrant => 'Extra grant';

  @override
  String get embassyLinkAttachScope => 'Attach tool list';

  @override
  String get embassyLinkRejectTitle => 'Reject this offer?';

  @override
  String embassyLinkRejectBody(String peer) {
    return 'The pending offer with $peer is rejected on chain.';
  }

  @override
  String get embassyLinkRevokeTitle => 'Revoke this link?';

  @override
  String embassyLinkRevokeBody(String peer) {
    return 'The link with $peer is revoked on chain. Jobs over it stop being accepted.';
  }

  @override
  String get embassyLinkSent => 'Sent to the chain.';

  @override
  String get embassyScopeExactHint =>
      'Enter exactly the list the other node offered you. If it doesn\'t match the hash on chain, nothing is sent.';

  @override
  String get embassyScopeKindLabel => 'Which list';

  @override
  String get embassyScopeKindPending => 'Pending offer';

  @override
  String get embassyScopeKindAgreed => 'Agreed scope';

  @override
  String get embassyScopeKindGrant => 'Extra grant';

  @override
  String get embassyScopeLabel => 'Tools';

  @override
  String get embassyScopeHelper =>
      'One toolset/tool per line (or comma-separated).';

  @override
  String get embassyScopeEmpty => 'Add at least one tool.';

  @override
  String embassyScopeBadEntry(String entry) {
    return '\"$entry\" isn\'t in the form toolset/tool.';
  }

  @override
  String embassyScopeTooMany(int max) {
    return 'At most $max tools.';
  }

  @override
  String get embassyProposeTitle => 'Propose a link';

  @override
  String get embassyPeerAddressLabel => 'Node address';

  @override
  String get embassyAddressInvalid =>
      'Enter a 0x address with 40 hex characters.';

  @override
  String get embassyPropose => 'Propose link';

  @override
  String get embassyPoliciesBlurb =>
      'Any matching deny rule rejects the job. All other jobs require Officer approval.';

  @override
  String get embassyPoliciesEmpty =>
      'No rules yet — every inbound job waits for approval.';

  @override
  String get embassyPolicyModeApprove => 'Request Officer approval';

  @override
  String get embassyPolicyModeDeny => 'Deny';

  @override
  String get embassyPolicyPeerLabel => 'Node';

  @override
  String get embassyPolicyPeerHint => '0x… or *';

  @override
  String get embassyPolicyToolLabel => 'Tool';

  @override
  String get embassyPolicyToolHint => 'toolset/tool or *';

  @override
  String get embassyPolicyModeLabel => 'Action';

  @override
  String get embassyPolicyPeerInvalid => 'Use a 0x address or * for any node.';

  @override
  String get embassyPolicyToolInvalid => 'Use toolset/tool or * for any tool.';

  @override
  String get embassyPolicyNew => 'Add rule';

  @override
  String get embassyPolicyEditTitle => 'Edit rule';

  @override
  String get embassyPolicyEdit => 'Edit';

  @override
  String get embassyPolicyColUpdated => 'Updated';

  @override
  String get embassyPolicyAnyNode => 'All nodes';

  @override
  String get embassyPolicyAnyTool => 'All tools';

  @override
  String get embassyPolicyOtherNode => 'Other address…';

  @override
  String get embassyPolicyOtherTool => 'Other tool…';

  @override
  String get embassyPolicyNodeAddress => 'Node address';

  @override
  String get embassyPolicyToolName => 'Tool name';

  @override
  String get embassyPolicyChoose => 'Choose';

  @override
  String get embassyPolicyReplaces =>
      'A rule for this node and tool already exists. Saving replaces it.';

  @override
  String get embassyPolicyNodesUnavailable =>
      'Partners could not be read. Type the address.';

  @override
  String get embassyPolicyToolsUnavailable =>
      'Tools could not be read. Type the name.';

  @override
  String embassyPolicyCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count rules',
      one: '1 rule',
    );
    return '$_temp0';
  }

  @override
  String get embassyPolicySave => 'Save rule';

  @override
  String get embassyPolicyDeleteTitle => 'Delete this rule?';

  @override
  String embassyPolicyDeleteBody(String peer, String tool) {
    return 'Rule for $peer · $tool is removed.';
  }

  @override
  String get embassyNodeTitle => 'This node';

  @override
  String get embassyKeyMismatchTitle => 'Encryption key mismatch';

  @override
  String get embassyRegistered => 'Registered';

  @override
  String get embassyNotRegistered => 'Not registered';

  @override
  String get embassyDisplayNameLabel => 'Display name';

  @override
  String get embassyBlobEndpointLabel => 'Blob endpoint';

  @override
  String get embassyKeyVersionsLabel => 'KEY';

  @override
  String embassyKeyVersions(int local, int chain) {
    return 'v$local here · v$chain on chain';
  }

  @override
  String get embassyGasTitle => 'Gas';

  @override
  String embassyGasBalance(String amount) {
    return '$amount MON';
  }

  @override
  String get embassyGasBalanceUnknown => 'Balance unknown';

  @override
  String get embassyGasLow => 'Low';

  @override
  String get embassyGasCritical => 'Critical';

  @override
  String get embassyUpdateTitle => 'Update registration';

  @override
  String get embassyUpdate => 'Save changes';

  @override
  String get embassyRotateKey => 'Rotate key';

  @override
  String get embassyDeregister => 'Deregister';

  @override
  String get embassyRotateTitle => 'Rotate the encryption key';

  @override
  String get embassyRotateBody =>
      'A new key is generated and published. Jobs already sealed to the old key can still finish after a normal rotation.';

  @override
  String get embassyRotateNormal => 'Normal rotation';

  @override
  String get embassyRotateCompromised => 'The old key is compromised';

  @override
  String get embassyRotateCompromisedConfirm =>
      'I understand that jobs sealed to the old key will be refused.';

  @override
  String get embassyDeregisterTitle => 'Deregister this node?';

  @override
  String get embassyDeregisterBody =>
      'The node leaves the registry: other nodes can no longer find it or send it jobs. Type this node\'s address to confirm.';

  @override
  String get embassyDeregisterTypeLabel => 'Node address';

  @override
  String get embassyErrInvalidDisplayName =>
      'Display name must be 1–64 bytes with no control characters.';

  @override
  String get embassyErrInvalidBlobEndpoint =>
      'Blob endpoint must be a public https origin like https://host[:port] — no path, query or credentials.';

  @override
  String get stdioPkgBlurb =>
      'Packages that \"local command\" MCP servers may run. Only an entry approved here, at its exact version, can start — nobody can run anything else. Review what a package does before approving it.';

  @override
  String get stdioPkgEmpty =>
      'No packages yet. Requests from users appear here.';

  @override
  String get stdioPkgLoadFailed => 'Could not load the package list.';

  @override
  String get stdioPkgPending => 'Awaiting approval';

  @override
  String get stdioPkgApproved => 'Approved';

  @override
  String get stdioPkgRejected => 'Rejected';

  @override
  String stdioPkgRuns(String command) {
    return 'Runs: $command';
  }

  @override
  String stdioPkgRequestedBy(String wallet) {
    return 'Requested by $wallet';
  }

  @override
  String get stdioPkgEditArgs => 'Command arguments (space-separated)';

  @override
  String get stdioPkgAllowArgs => 'Let users append arguments';

  @override
  String get stdioPkgArgPattern => 'Allowed argument pattern (regex, optional)';

  @override
  String get stdioPkgArgPatternHelper =>
      'Without a pattern, arguments that look like options (starting with -) are refused.';

  @override
  String get stdioPkgRequiredEnv =>
      'Required environment variables (comma-separated)';

  @override
  String get stdioPkgNote => 'Note';

  @override
  String get stdioPkgApprove => 'Approve';

  @override
  String get stdioPkgReapprove => 'Approve again';

  @override
  String get stdioPkgReject => 'Reject';

  @override
  String get stdioPkgRevoke => 'Revoke';

  @override
  String get stdioPkgUpdated => 'Package updated.';

  @override
  String get stdioPkgSaveFailed => 'The server refused this change.';

  @override
  String get toolsetImportMcpAdminOnly =>
      'The server refused this request — you may not have permission to register this MCP server.';

  @override
  String get toolsetImportMcpPreview => 'Preview tools';

  @override
  String get toolsetImportMcpPreviewFailed =>
      'Could not read the MCP server\'s tool list.';

  @override
  String get toolsetImportMcpNoToolsFound => 'The server reported no tools.';

  @override
  String toolsetImportMcpTransport(String transport) {
    return 'Transport: $transport';
  }

  @override
  String toolsetImportMcpSelected(int selected, int total) {
    return '$selected of $total selected';
  }

  @override
  String get toolsetImportMcpSelectAll => 'Select all';

  @override
  String get toolsetImportMcpClearSelection => 'Clear';

  @override
  String get toolsetImportMcpChangeEndpoint => 'Change endpoint';

  @override
  String get toolsetImportMcpNoSelection => 'Select at least one tool.';

  @override
  String get toolsetResync => 'Re-sync tools';

  @override
  String toolsetResyncDone(int added, int deactivated) {
    return '$added added, $deactivated deactivated.';
  }

  @override
  String get toolsetResyncFailed => 'Re-sync failed.';

  @override
  String get toolsetToolAccess => 'TOOL ACCESS';

  @override
  String get toolsetToolAccessHint =>
      'Turn a tool off to stop it being callable. With none selected every tool stays callable.';

  @override
  String get toolsetToolAccessSaved => 'Tool access updated.';

  @override
  String get toolsetToolAccessFailed => 'Could not update tool access.';

  @override
  String get agentToolGrantsTitle => 'TOOLS / PERMISSIONS';

  @override
  String get agentToolGrantsHint =>
      'Choose which registered toolsets this agent may call.';

  @override
  String get agentToolGrantsEmpty => 'No toolsets are available to grant yet.';

  @override
  String get agentToolGrantsForbidden =>
      'That toolset is not visible to your wallet.';

  @override
  String get agentToolGrantsFailed => 'Could not update the permission.';

  @override
  String get agentToolGrantsAllTools => 'All tools';

  @override
  String agentToolGrantsSubset(int count, int total) {
    return '$count of $total tools';
  }

  @override
  String get agentToolGrantsToolAccess => 'Tool access';

  @override
  String get legendMcpToolsetsEmpty => 'No toolsets registered yet.';

  @override
  String get legendMcpToolsetsLoading => 'Loading toolsets…';

  @override
  String get legendMcpImportToolset => '+ Import new toolset';

  @override
  String settingsToolsCount(int count) {
    return '$count tools';
  }

  @override
  String get settingsDailyQuota => 'Daily quota';

  @override
  String get settingsEngineDegraded => 'Temporal engine · Degraded';

  @override
  String get settingsEngineConnected => 'Temporal engine · Connected';

  @override
  String get settingsEngineFallbackBody =>
      'Running in fallback (in-process) mode — work still completes.';

  @override
  String get settingsEngineHealthyBody =>
      'Durable queue healthy. All runs attached to Temporal.';

  @override
  String get settingsSimulateRecovery => 'Simulate recovery';

  @override
  String get settingsSimulateFailure => 'Simulate failure';

  @override
  String get settingsWorkflowRuns => 'WORKFLOW RUNS';

  @override
  String settingsRetries(String count) {
    return 'retries $count';
  }

  @override
  String get settingsReflexHeader => 'REFLEX · AUTONOMIC FAILOVER';

  @override
  String get settingsClaimCheckLabel => 'Claim-check: ';

  @override
  String get settingsConnectWalletConnectors => 'Sign in to manage connectors.';

  @override
  String get settingsNoConnectors => 'No connectors yet.';

  @override
  String get settingsErrRotate => 'Could not rotate the token — try again.';

  @override
  String get settingsConnectWalletAddConnector => 'Sign in to add a connector.';

  @override
  String get settingsErrConnectorRequired => 'Name and base URL are required.';

  @override
  String get settingsErrConnectorCreate =>
      'Could not create the connector — try again.';

  @override
  String get settingsAddConnector => 'Add connector';

  @override
  String get settingsConnectorNameLabel => 'Connector name';

  @override
  String get settingsBaseUrlLabel => 'Base URL';

  @override
  String get settingsAllowedTargetsLabel => 'Allowed targets';

  @override
  String get settingsAllowedTargetsField => 'Allowed targets (comma-separated)';

  @override
  String get settingsCreate => 'Create';

  @override
  String get settingsConnNever => 'Never used';

  @override
  String get settingsConnActive => 'Active';

  @override
  String get settingsConnIdle => 'Idle';

  @override
  String get settingsAllowed => 'ALLOWED';

  @override
  String get settingsAny => 'any';

  @override
  String get settingsRotateToken => 'Rotate token';

  @override
  String get toolsetBackLink => 'Toolsets';

  @override
  String toolsetImportedFrom(String host) {
    return 'imported from $host';
  }

  @override
  String get toolsetDemoData => 'DEMO DATA';

  @override
  String get toolsetCallableTools => 'CALLABLE TOOLS';

  @override
  String get toolsetNoTools => 'No tools generated yet.';

  @override
  String get toolsetQuota => 'QUOTA';

  @override
  String get toolsetQuotaDaily => 'Daily';

  @override
  String get toolsetQuotaMonthly => 'Monthly';

  @override
  String get toolsetDailyLimit => 'Daily limit';

  @override
  String get toolsetMonthlyLimit => 'Monthly limit';

  @override
  String get toolsetSpendPerCall => 'Spend / call';

  @override
  String get toolsetCredentials => 'CREDENTIALS';

  @override
  String toolsetCredentialStored(String authType) {
    return '$authType credential ••••••••';
  }

  @override
  String get toolsetCredentialNone => 'No credential — public API';

  @override
  String get toolsetCredStored => 'Stored';

  @override
  String get toolsetCredNone => 'None';

  @override
  String get toolsetCredentialEdit => 'Update';

  @override
  String get toolsetCredentialEditTitle => 'Update credential';

  @override
  String get toolsetCredentialOauthNotice =>
      'OAuth refresh-token credentials can\'t be rotated here yet — re-import the toolset to change them.';

  @override
  String get toolsetCredentialFieldType => 'Auth type';

  @override
  String get toolsetCredentialAuthBearer => 'Bearer token';

  @override
  String get toolsetCredentialAuthApiKey => 'API key';

  @override
  String get toolsetCredentialAuthBasic => 'Basic auth';

  @override
  String get toolsetCredentialFieldValue => 'New credential value';

  @override
  String get toolsetCredentialFieldValueHint =>
      'Leave blank to keep the stored one';

  @override
  String get toolsetCredentialFieldLocation => 'Sent via';

  @override
  String get toolsetCredentialLocationHeader => 'Header';

  @override
  String get toolsetCredentialLocationQuery => 'Query parameter';

  @override
  String get toolsetCredentialFieldParamName => 'Header / query name';

  @override
  String get toolsetCredentialFieldParamNameHint =>
      'e.g. Authorization, x-api-key';

  @override
  String get toolsetCredentialUpdated => 'Credential updated.';

  @override
  String get toolsetCredentialUpdateFailed =>
      'Could not update the credential.';

  @override
  String get toolsetCredentialForbidden =>
      'Only the toolset owner can rotate its credential.';

  @override
  String get toolsetQuotaEdit => 'Edit';

  @override
  String get toolsetQuotaEditTitle => 'Edit quota';

  @override
  String get toolsetQuotaFieldDaily => 'Daily limit — 0 = unlimited';

  @override
  String get toolsetQuotaFieldMonthly => 'Monthly limit — 0 = unlimited';

  @override
  String get toolsetQuotaInvalid => 'Enter a whole number of 0 or more.';

  @override
  String get toolsetQuotaUpdated => 'Quota updated.';

  @override
  String get toolsetQuotaUpdateFailed => 'Could not update the quota.';

  @override
  String get toolsetQuotaForbidden =>
      'Only the toolset owner or an admin can edit its quota.';

  @override
  String get cardEditorNotFound => 'Agent not found.';

  @override
  String get cardEditorEyebrow => 'OWNER · CARD EDITOR';

  @override
  String get cardEditorSaveChanges => 'Save changes';

  @override
  String get cardEditorStatusIdle => 'All changes saved';

  @override
  String get cardEditorStatusDirty => 'Unsaved changes';

  @override
  String get cardEditorStatusSaving => 'Saving…';

  @override
  String get cardEditorStatusSaved => 'Saved';

  @override
  String get cardEditorStatusError => 'Save failed';

  @override
  String get cardEditorAccentHint =>
      'Also tints the glow of your agent\'s automatic character.';

  @override
  String get cardEditorTitleLength => 'Title needs 3–100 characters';

  @override
  String get cardEditorDescriptionLength =>
      'Description needs 10–500 characters';

  @override
  String get cardEditorTitle => 'TITLE';

  @override
  String get cardEditorDescription => 'DESCRIPTION';

  @override
  String get cardEditorEmblemAccent => 'EMBLEM ACCENT';

  @override
  String get cardEditorImageEngine => 'IMAGE ENGINE';

  @override
  String get cardEditorEngineCurrent => 'Sigil · figureless';

  @override
  String get cardEditorEngineCompare => 'Compare Sigil · Character · Scene';

  @override
  String get cardEditorForgeTitle => 'CHARACTER';

  @override
  String get cardEditorForgeHint =>
      'Describe the character, e.g. bearded wizard with a staff';

  @override
  String get cardEditorForgeSuggest => 'Suggest';

  @override
  String get cardEditorForgeDesignForAgent => 'Design for this agent';

  @override
  String get cardEditorForgeAiThinking => 'AI is designing…';

  @override
  String get cardEditorForgeAiPreview => 'AI suggestion · not applied yet';

  @override
  String get cardEditorForgeAiFallback =>
      'AI unavailable — showing a quick keyword match.';

  @override
  String get cardEditorForgeApply => 'Apply';

  @override
  String get cardEditorForgeDiscard => 'Discard';

  @override
  String get cardEditorForgePreview => 'Preview · not applied yet';

  @override
  String get cardEditorForgeRandomize => 'Randomize';

  @override
  String get cardEditorForgeUndo => 'Undo';

  @override
  String get cardEditorForgeRedo => 'Redo';

  @override
  String get cardEditorForgeReset => 'Reset to automatic';

  @override
  String get cardEditorForgeColors => 'COLORS';

  @override
  String get cardEditorForgeNone => 'None';

  @override
  String get cardEditorToolsTitle => 'TOOLS & AUTHORITY';

  @override
  String get cardEditorToolsSubtitle =>
      'This agent may only call toolsets you grant here — granting narrows what you already see, never widens it.';

  @override
  String get cardEditorToolsLoading => 'Loading toolsets…';

  @override
  String get cardEditorToolsLoadError => 'Could not load toolsets.';

  @override
  String get cardEditorToolsEmpty =>
      'No toolsets are visible yet — register one in Settings ▸ Developer ▸ MCP Bridge first.';

  @override
  String get cardEditorToolsAllEnabled => 'All tools enabled';

  @override
  String cardEditorToolsCountEnabled(int count) {
    return '$count tool(s) enabled';
  }

  @override
  String cardEditorToolsGrantSemantic(String toolset) {
    return 'Grant this agent access to $toolset';
  }

  @override
  String get cardEditorToolsManage => 'Manage';

  @override
  String cardEditorToolsManageTitle(String toolset) {
    return 'Tools for $toolset';
  }

  @override
  String get cardEditorToolsManageEmpty =>
      'This toolset exposes no tools to narrow.';

  @override
  String get cardEditorToolsManageSave => 'Save';

  @override
  String get cardEditorToolsManageCancel => 'Cancel';

  @override
  String get cardEditorToolsGrantFailed =>
      'Could not grant this toolset — it may no longer be visible to you.';

  @override
  String get cardEditorToolsUpdateFailed =>
      'Could not update the tool selection.';

  @override
  String get engineSigilName => 'Sigil';

  @override
  String get engineCharacterName => 'Character';

  @override
  String get engineSceneName => 'Scene / Aura';

  @override
  String get engineSigilTagline => 'Figureless emblem · brand default';

  @override
  String get engineCharacterTagline => 'Stylized avatar · collectible';

  @override
  String get engineSceneTagline => 'Atmospheric · rarity-reactive';

  @override
  String get engineSigilNote =>
      'Abstract heraldic mark. Archetype-tinted, no characters. Scales down crisply — the safe, consistent default.';

  @override
  String get engineCharacterNote =>
      'A stylized figure for the archetype. Richer personality and trading-card energy for hero placements.';

  @override
  String get engineSceneNote =>
      'Generative panel with aura and particles. Rarity drives glow, foil and density — Legendary shimmers.';

  @override
  String get engineEyebrow => 'CARD IMAGE · RENDER ENGINES';

  @override
  String get engineTitle => 'Image Engines';

  @override
  String get engineIntroPre => 'The same agent — ';

  @override
  String get engineIntroPost =>
      ' — rendered three ways. The card frame, title, archetype tag, rarity badge, saves and creator stay identical; only the image region’s art style changes.';

  @override
  String get engineArchetypeMapTitle =>
      '8 ARCHETYPE COLORS · ONE EMBLEM, EIGHT TINTS';

  @override
  String get engineBackCardEditor => 'Card Editor';

  @override
  String get engineRarityModulation => 'RARITY MODULATION';

  @override
  String get engineLegendary => 'LEGENDARY';

  @override
  String get engineOracleLabel => 'ORACLE';

  @override
  String get engineRoleWizard => 'Backend & code';

  @override
  String get engineRoleStrategist => 'Planning & PM';

  @override
  String get engineRoleOracle => 'Data & analytics';

  @override
  String get engineRoleGuardian => 'Security & infra';

  @override
  String get engineRoleArtisan => 'Frontend & design';

  @override
  String get engineRoleBard => 'Creative & writing';

  @override
  String get engineRoleScholar => 'Research & education';

  @override
  String get engineRoleMerchant => 'Business & marketing';

  @override
  String get squadConnectWallet => 'Sign in to run Tester Squad actions.';

  @override
  String get squadPickAgentFirst =>
      'Add an agent to your library first, then pick it above.';

  @override
  String squadRerunQueued(Object p0) {
    return 'Re-run queued for $p0.';
  }

  @override
  String get squadRerunFailed => 'Could not queue the re-run — try again.';

  @override
  String get squadRunFailed => 'Could not queue the squad run — try again.';

  @override
  String get squadKicker => 'DEVELOPER · QA GUILD';

  @override
  String get squadTitle => 'Tester Squad';

  @override
  String get squadSubtitle =>
      'Synthetic personas that automatically exercise your AI flows and report back.';

  @override
  String get squadProvingGrounds => 'Proving Grounds';

  @override
  String get squadRunButton => 'Run Test Squad';

  @override
  String get squadTabRoster => 'Roster';

  @override
  String get squadTabLiveRun => 'Live Run';

  @override
  String get squadTabResults => 'Results';

  @override
  String get squadTargetLabel => 'TARGET';

  @override
  String get squadRunsPerPersona => 'RUNS PER PERSONA';

  @override
  String get squadNoRunsTitle => 'No runs yet';

  @override
  String get squadNoRunsMessage =>
      'Queue a squad run from the Roster tab to see it here.';

  @override
  String get squadGoToRoster => 'Go to Roster';

  @override
  String get squadRunningAgainst => 'Running against: ';

  @override
  String get squadLastRunAgainst => 'Last run against: ';

  @override
  String squadRunsComplete(Object p0, Object p1) {
    return '$p0 / $p1 runs complete';
  }

  @override
  String get squadNoBugsTitle => 'No bug reports yet';

  @override
  String get squadNoBugsMessage =>
      'Save a bug from a run and it will show up here for triage.';

  @override
  String get squadTestingAgent => 'Testing agent';

  @override
  String get squadNoAgentsInline =>
      'No agents in your library yet — save one to run tests.';

  @override
  String get squadDecreaseRuns => 'Decrease runs';

  @override
  String get squadIncreaseRuns => 'Increase runs';

  @override
  String get squadPersonaSecurity => '⚠ Security';

  @override
  String get squadPersonaDefault => 'Default';

  @override
  String get squadPersonaNotRun => 'Not run yet';

  @override
  String squadEnablePersona(Object p0) {
    return 'Enable $p0';
  }

  @override
  String get squadLaneRunning => 'Running…';

  @override
  String get squadLaneDone => 'DONE';

  @override
  String get squadRerun => 'Re-run';

  @override
  String get creditsBackWallet => 'Wallet';

  @override
  String get creditsEyebrow => 'LEDGER';

  @override
  String get creditsTitle => 'Credit History';

  @override
  String get creditsSubtitle =>
      'Every credit earned and spent, settled on-chain. Balance: ';

  @override
  String get creditsEmptyTitle => 'No transactions yet';

  @override
  String get creditsEmptyBody =>
      'Runs, sigil generations, and top-ups will show up here.';

  @override
  String get creditsErrorTitle => 'Could not load credit history';

  @override
  String get creditsErrorBody =>
      'The ledger did not respond — check your connection and try again.';

  @override
  String get walletEyebrow => 'ON-CHAIN IDENTITY';

  @override
  String get walletTitle => 'Wallet';

  @override
  String get walletOr => 'or';

  @override
  String get walletSigningTitle => 'Sign the challenge';

  @override
  String get walletSigningBody =>
      'Check your wallet and approve the one-time signature request to finish signing in.';

  @override
  String get walletWrongNetworkTitle => 'Wrong network';

  @override
  String get walletWrongNetworkBody =>
      'Agent Tale settles credits on Monad — switch to continue.';

  @override
  String get walletSwitchCta => 'Switch to Monad';

  @override
  String walletAddrMonad(Object p0) {
    return '$p0 · Monad';
  }

  @override
  String get cliLoginTitle => 'Terminal Login';

  @override
  String get cliLoginBody =>
      'An Agent Tale terminal app is requesting access. Connect your wallet to authorize it — your private key never leaves your wallet.';

  @override
  String get cliLoginConnectCta => 'Connect Wallet';

  @override
  String get cliLoginConnecting =>
      'Check your wallet and approve the signature request…';

  @override
  String get cliLoginSuccess =>
      'Login complete — you can close this tab and return to the terminal.';

  @override
  String get cliLoginMetaMaskMissing =>
      'MetaMask not detected. Install the MetaMask extension to continue.';

  @override
  String get cliLoginErrorGeneric => 'Something went wrong. Please try again.';

  @override
  String get cliLoginInvalidCallbackTitle => 'Invalid login link';

  @override
  String get cliLoginInvalidCallbackBody =>
      'This link\'s callback address isn\'t a local application — refusing to send login credentials to it.';

  @override
  String get authorizeTitle => 'Authorize Agent Tale TUI';

  @override
  String get authorizeBody =>
      'The Agent Tale terminal app wants to sign in as you.';

  @override
  String authorizeSignedInAs(Object p0) {
    return 'Signed in as $p0';
  }

  @override
  String get authorizeCta => 'Authorize';

  @override
  String get authorizeCancelCta => 'Cancel';

  @override
  String get authorizeInvalidCallbackTitle => 'Invalid login link';

  @override
  String get authorizeInvalidCallbackBody =>
      'This link\'s callback address isn\'t a local application — refusing to send login credentials to it.';

  @override
  String get walletConnected => 'Connected';

  @override
  String walletAddrCircle(Object p0) {
    return '$p0 · Circle';
  }

  @override
  String get walletAddressCopied => 'Address copied to clipboard.';

  @override
  String get walletCreditBalance => 'CREDIT BALANCE';

  @override
  String get walletCreditsUnit => 'credits';

  @override
  String get walletLowCredits => 'Low credits';

  @override
  String get walletTopUp => 'Top up';

  @override
  String get walletHistory => 'History';

  @override
  String get walletStatSpent => 'Spent this month';

  @override
  String get walletStatRuns => 'Agents run';

  @override
  String get walletStatEarned => 'Earned (royalties)';

  @override
  String get walletBuyTitle => 'Buy Credits';

  @override
  String get walletBuyBody => '1 MON = 100 credits. Settled on Monad testnet.';

  @override
  String walletBuySemantic(Object p0, Object p1) {
    return 'Buy $p0 credits for $p1 MON';
  }

  @override
  String get toolsetStatusEnabled => 'Enabled';

  @override
  String get toolsetStatusDegraded => 'Degraded';

  @override
  String get toolsetStatusBroken => 'Broken';

  @override
  String get toolsetStatusPublished => 'Published';

  @override
  String get toolsetStatusPrivate => 'Private';

  @override
  String get toolsetDefaultBadge => 'Default';

  @override
  String get toolsetSetDefaultLabel => 'Platform default';

  @override
  String get toolsetSetDefaultHint =>
      'Every agent may use this toolset without an explicit grant. Marking it default also publishes it.';

  @override
  String get toolsetSetDefaultUpdated => 'Updated.';

  @override
  String get toolsetSetDefaultFailed => 'Could not update — try again.';

  @override
  String get toolsetSetDefaultForbidden =>
      'Only admins may set a platform default.';

  @override
  String get toolsetToolPending => 'pending';

  @override
  String get toolsetToolBroken => 'broken';

  @override
  String get toolsetUnlimited => 'Unlimited';

  @override
  String get settingsSecretOnce =>
      'This secret is shown only once. Store it somewhere safe — afterwards only the masked prefix is visible.';

  @override
  String get settingsKeyWarnPost =>
      ' at creation — copy and store it then. Afterwards only the masked prefix is visible.';

  @override
  String get settingsReflexBody =>
      'When the durable engine can\'t dial or an activity errors, work reflexively falls back to in-process execution — nothing is lost.';

  @override
  String get settingsClaimCheckBody =>
      'large image payloads stay out-of-band, never entering the workflow payload.';

  @override
  String get settingsDevBlurb =>
      'The bridge between intelligence and action. Manage keys, import external APIs as MCP tools, watch the orchestration engine, and tunnel into private services.';

  @override
  String get settingsConnectorsBlurb =>
      'Secure tunnels that reach private or internal services so agents can act on data behind your firewall.';

  @override
  String get settingsAddConnectorTitle => 'Add connector';

  @override
  String get settingsAiBlurb =>
      'Choose the AI provider for every AI usage across the platform — Lore, Assistant, Legend, AI Pipeline, MCP Bridge, MCP Base. Enter a base URL and API key; changes take effect within seconds, no restart.';

  @override
  String get settingsAiProvider => 'Provider';

  @override
  String get settingsAiProviderDefault => 'Default (native)';

  @override
  String get settingsAiBaseUrl => 'Base URL (optional)';

  @override
  String get settingsAiBaseUrlRequired => 'Base URL';

  @override
  String get settingsAiApiKey => 'API key';

  @override
  String get settingsAiApiKeySaved => '•••• saved — leave blank to keep';

  @override
  String get settingsAiApiKeyEnter => 'Enter API key';

  @override
  String get settingsAiModel => 'Model';

  @override
  String get settingsAiTest => 'Test connection';

  @override
  String get settingsAiTestFailed => 'Test failed';

  @override
  String get settingsAiSave => 'Save configuration';

  @override
  String get settingsAiSaving => 'Saving…';

  @override
  String get settingsAiSaved => 'AI configuration saved';

  @override
  String get settingsAiSaveFailed => 'Could not save configuration';

  @override
  String get guildStatMembers => 'Members';

  @override
  String get guildStatSharedAgents => 'Shared agents';

  @override
  String get guildRoomErrorTitle => 'Could not open the Round Table';

  @override
  String guildRoomAgentCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count agents in the room',
      one: '1 agent in the room',
    );
    return '$_temp0';
  }

  @override
  String get guildErrorTitle => 'Could not load guilds';

  @override
  String get guildEmptyTitle => 'No guilds yet';

  @override
  String get guildEmptyBody =>
      'Be the first to found a guild around a shared automation goal.';

  @override
  String get legendSaveTooltip => 'Save this workflow';

  @override
  String get legendPublished => 'Published';

  @override
  String get legendStarterWorkflow => 'Starter workflow';

  @override
  String get legendTidyUp => 'Tidy up';

  @override
  String get legendLoad => 'Load';

  @override
  String get legendExportJson => 'Export JSON';

  @override
  String get legendClearCanvas => 'Clear canvas';

  @override
  String get legendNodesAdded => 'NODES ADDED';

  @override
  String get legendNodesRemoved => 'NODES REMOVED';

  @override
  String get legendEdgesAdded => 'EDGES ADDED';

  @override
  String get legendEdgesRemoved => 'EDGES REMOVED';

  @override
  String missionDetailRunning(Object steps) {
    return 'Running · $steps';
  }

  @override
  String get missionStatusRunning => 'Running';

  @override
  String get profileStatAgents => 'agents';

  @override
  String get profileStatSaves => 'saves';

  @override
  String get profileStatFollowers => 'followers';

  @override
  String get squadStatTotalRuns => 'Total runs';

  @override
  String get squadStatAllTime => 'all time';

  @override
  String get squadStatCompleted => 'Completed';

  @override
  String get squadStatRunsDone => 'runs done';

  @override
  String get squadStatBugReports => 'Bug reports';

  @override
  String get squadStatSavedNotes => 'saved notes';

  @override
  String get squadStatHighSeverity => 'High severity';

  @override
  String get squadStatNeedsAttention => 'needs attention';

  @override
  String get squadLaneQueued => 'Queued';

  @override
  String walletBuyChip(String mon, int credits) {
    return '$mon MON\n$credits cr';
  }

  @override
  String get dungeonMasterEyebrow => 'AI TEAM BUILDER';

  @override
  String get dungeonMasterFindTeam => 'Find My Team';

  @override
  String get dungeonMasterAnalyzing => 'Analyzing your challenge…';

  @override
  String get dungeonMasterSelecting =>
      'Selecting the best agents for your team';

  @override
  String get dungeonMasterOnline => 'AI team builder · Online';

  @override
  String get dungeonMasterPlanner => 'PLANNER';

  @override
  String get dungeonMasterSwap => 'Swap';

  @override
  String get dungeonMasterSessionsTitle => 'Sessions';

  @override
  String get dungeonMasterSessionsNew => 'New session';

  @override
  String get dungeonMasterSessionsEmpty =>
      'No sessions yet — describe a goal to start one.';

  @override
  String get dungeonMasterSessionsRename => 'Rename';

  @override
  String get dungeonMasterSessionsRenameTitle => 'Rename session';

  @override
  String get dungeonMasterSessionsDeleteTitle => 'Delete session?';

  @override
  String get dungeonMasterSessionsDeleteMessage =>
      'This removes the conversation and its team suggestion permanently.';

  @override
  String get dungeonMasterSessionsLoadFailed =>
      'Could not load the session — try again.';

  @override
  String get dungeonMasterSessionsHistory => 'Session history';

  @override
  String dungeonMasterSessionsMessages(int count) {
    return '$count messages';
  }

  @override
  String get dungeonMasterSwapSheetTitle =>
      'Choose a replacement from your library';

  @override
  String get dungeonMasterSwapEmpty =>
      'No agents in your library yet — add some from the store first.';

  @override
  String get dungeonMasterUnreachable =>
      'I could not reach the Dungeon Master. Please try again.';

  @override
  String get dungeonMasterLegendCreated =>
      'Legend workflow created from this team.';

  @override
  String get dungeonMasterMissionSaved => 'Mission draft saved from this team.';

  @override
  String dungeonMasterGuildCreated(int count) {
    return 'Guild created with $count members.';
  }

  @override
  String get dungeonMasterBridgeFailed =>
      'Could not complete the action — try again.';

  @override
  String get dungeonMasterBuildLegend => 'Build as Legend workflow';

  @override
  String get dungeonMasterSaveMission => 'Save as Mission';

  @override
  String get dungeonMasterCreateGuild => 'Create Guild';

  @override
  String get dungeonMasterInputHint => 'Message Dungeon Master…';

  @override
  String get dungeonMasterTitle => 'Dungeon Master';

  @override
  String get gmNewChat => 'New chat';

  @override
  String get gmPinnedSection => 'Pinned';

  @override
  String get gmProjectsSection => 'Projects';

  @override
  String get gmRecentsSection => 'Recents';

  @override
  String get gmSearchPlaceholder => 'Search chats...';

  @override
  String get gmProjectNewTitle => 'New Project';

  @override
  String get gmProjectNameLabel => 'Project Name';

  @override
  String get gmProjectInstructionsLabel => 'Custom Instructions / Context';

  @override
  String get gmEmptyChatTitle => 'What\'s on the agenda today?';

  @override
  String get gmEmptyChatSubtitle =>
      'Explore team formations, brainstorm problem solvers, or work on project milestones.';

  @override
  String get gmNoPinnedSessions => 'No pinned chats';

  @override
  String get gmNoRecentSessions => 'No recent chats';

  @override
  String get gmNoProjects => 'No projects yet';

  @override
  String get gmPinChat => 'Pin chat';

  @override
  String get gmUnpinChat => 'Unpin chat';

  @override
  String get gmDeleteProject => 'Delete project';

  @override
  String get gmEditProject => 'Edit project';

  @override
  String get gmAllProjects => 'All chats';

  @override
  String gmActiveProjectBadge(String name) {
    return 'Project: $name';
  }

  @override
  String get gmSidebarExpand => 'Expand sidebar';

  @override
  String get gmSidebarCollapse => 'Collapse sidebar';

  @override
  String get gmSearchSessions => 'Search sessions…';

  @override
  String get gmSearchEmpty => 'No sessions matching your search';

  @override
  String get gmSectionPinned => 'Pinned';

  @override
  String get gmSectionProjects => 'Projects';

  @override
  String get gmSectionRecents => 'Recents';

  @override
  String get gmPinSession => 'Pin session';

  @override
  String get gmUnpinSession => 'Unpin session';

  @override
  String get gmPinnedEmpty => 'No pinned sessions';

  @override
  String get gmRecentsEmpty => 'No recent sessions';

  @override
  String get gmNewProject => 'New project';

  @override
  String get gmDeleteProjectConfirm =>
      'This removes the project. Its sessions will remain as unassigned.';

  @override
  String get gmProjectName => 'Project name';

  @override
  String get gmProjectNameHint => 'e.g. Q4 Competitor Analysis';

  @override
  String get gmProjectInstructions => 'Custom instructions / Context';

  @override
  String get gmProjectInstructionsHint =>
      'Provide instructions or context Dungeon Master should consider for this project…';

  @override
  String get gmProjectEmpty =>
      'No projects yet — create one to organize your sessions.';

  @override
  String get gmAllProjectsFilter => 'All sessions';

  @override
  String get gmClearProjectFilter => 'Clear project filter';

  @override
  String get gmProjectContextCardTitle => 'PROJECT CONTEXT';

  @override
  String get gmChatEmptyTitle => 'What\'s on the agenda today?';

  @override
  String get gmChatEmptySubtitle =>
      'Describe your goal or pick a project. Dungeon Master will assemble the optimal agent team.';

  @override
  String gmProposalUpdated(int count) {
    return 'Proposed team updated ($count agents)';
  }

  @override
  String get gmViewInWorkMode => 'View in Work mode →';

  @override
  String get gmWorkNoTeam =>
      'No team proposal yet. Start a conversation in Plan to compose a team.';

  @override
  String get gmSwitchToPlan => 'Go to Plan';

  @override
  String get gmGoalCardTitle => 'CURRENT GOAL & PROBLEM';

  @override
  String get gmPlanSection => 'Action plan';

  @override
  String get gmOwnersSection => 'Owner Assignments';

  @override
  String get gmRisksSection => 'Risks';

  @override
  String get gmSuccessCriteriaSection => 'Success criteria';

  @override
  String get gmReflectionsTitle => 'Reflections';

  @override
  String get gmNoReflections => 'No reflection notes recorded yet.';

  @override
  String get gmAddReflection => 'Add Reflection';

  @override
  String get gmMoveToProject => 'Move to Project';

  @override
  String get gmChangeProject => 'Change Project';

  @override
  String get gmRemoveFromProject => 'Remove from Project';

  @override
  String get gmMentionAll => 'Whole team';

  @override
  String get gmRegenerateProposal => 'Regenerate Proposal';

  @override
  String get gmExecutionId => 'Execution ID';

  @override
  String get gmSummary => 'Summary';

  @override
  String get gmSaveReflection => 'Save Reflection';

  @override
  String get gmSelectProject => 'Select Project';

  @override
  String get gmNoProject => 'No Project';

  @override
  String get gmYou => 'You';

  @override
  String get gmCopy => 'Copy';

  @override
  String get gmSendTo => 'To:';

  @override
  String get gmTeamHeading => 'Team';

  @override
  String get gmChangePlan => 'Change the plan';

  @override
  String get gmChangePlanHint => 'What should change in the plan?';

  @override
  String get gmCopyMessage => 'Copy message';

  @override
  String get gmMessageCopied => 'Message copied to clipboard';

  @override
  String get gmCopyCode => 'Copy code';

  @override
  String get gmCodeCopied => 'Code copied to clipboard';

  @override
  String get gmExportMarkdown => 'Export as Markdown';

  @override
  String get gmExportSuccess => 'Session exported to clipboard & downloaded';

  @override
  String get gmStageReadingGoal => 'Reading goal & analyzing intent…';

  @override
  String get gmStageScanningLibrary => 'Scanning agent catalog & capabilities…';

  @override
  String get gmStageComposingTeam => 'Composing optimal agent squad…';

  @override
  String get gmStageDraftingPlan => 'Drafting execution plan & risk analysis…';

  @override
  String get gmStageStreaming => 'Synthesizing response…';

  @override
  String get gmThinkingDefault => 'Thinking…';

  @override
  String get gmMentionPopupTitle => 'Squad Mentions';

  @override
  String get gmMentionAllTeamDesc => 'Broadcast message to all squad members';

  @override
  String get gmMentionNoMatches => 'No matching squad members';

  @override
  String gmMentionAgentRole(String archetype, String role) {
    return '$archetype · $role';
  }

  @override
  String get gmRecordReflectionTitle => 'Record Execution Reflection';

  @override
  String get gmExecutionLabel => 'Execution';

  @override
  String get gmSelectFromRecent => 'Select from recent';

  @override
  String get gmEnterIdManually => 'Enter ID manually';

  @override
  String get gmSelectExecutionPlaceholder => 'Select an execution…';

  @override
  String get gmExecutionIdHint => 'Execution ID (e.g. 1042)';

  @override
  String get gmSummaryHint => 'Summary & key takeaways / lessons learned…';

  @override
  String get gmNoExecutionsFound => 'No recent executions found';

  @override
  String get gmReflectionSaved => 'Reflection saved';

  @override
  String get gmProjectLoreLabel => 'Project Knowledge (Lore Pack)';

  @override
  String get gmProjectLoreNone => 'None (No lore pack bound)';

  @override
  String get gmProjectToolsetsLabel => 'Bound MCP Toolsets';

  @override
  String get gmProjectToolsetsHint => 'e.g. github, postgres, web-search';

  @override
  String get gmProjectToolsetsNone => 'None (No toolsets bound)';

  @override
  String gmProjectLoreBadge(String name) {
    return 'Lore: $name';
  }

  @override
  String gmProjectToolsetsBadge(int count) {
    return 'Toolsets: $count';
  }

  @override
  String get searchGroupAgents => 'Agents';

  @override
  String get searchGroupWorkflows => 'Workflows';

  @override
  String get searchGroupMissions => 'Missions';

  @override
  String get searchGroupGuilds => 'Guilds';

  @override
  String searchSeeAll(Object p0, Object p1) {
    return 'See all $p0 in $p1';
  }

  @override
  String searchGroupNone(Object p0, Object p1) {
    return 'No $p0 match “$p1”.';
  }

  @override
  String searchNoResultsTitle(Object p0) {
    return 'No results for “$p0”';
  }

  @override
  String get searchNoResultsBody =>
      'Check the spelling, or try an archetype like “Oracle”.';

  @override
  String get searchQuickActions => 'Quick actions';

  @override
  String get searchQuickCreateAgent => 'Create new agent';

  @override
  String get searchQuickLegend => 'Open Legend builder';

  @override
  String get searchQuickGuild => 'New Guild';

  @override
  String get searchRecent => 'Recent';

  @override
  String get searchGoTo => 'Go to';

  @override
  String get searchHintNavigate => 'navigate';

  @override
  String get searchHintOpen => 'open';

  @override
  String get searchHintClose => 'close';

  @override
  String get searchHintBrand => 'Global search';

  @override
  String get searchClear => 'Clear';

  @override
  String get searchShortcutKey => '/';

  @override
  String get searchShort => 'Search…';

  @override
  String searchWorkflowNodes(Object p0) {
    return '$p0 nodes';
  }

  @override
  String searchGuildMembers(Object p0) {
    return '$p0 members';
  }

  @override
  String gmTitleSuffix(Object p0) {
    return '· $p0';
  }

  @override
  String get gmInputTitle => 'Describe the team you need';

  @override
  String get gmInputBody =>
      'Tell Dungeon Master the goal in plain language. It\'ll compose a team of 3–5 agents from the store and your collection.';

  @override
  String get gmInputHint => 'Build me a research team for competitor analysis';

  @override
  String get gmComposeHint => 'Ctrl + Enter to compose';

  @override
  String get gmExample1 => 'Build me a research team for competitor analysis';

  @override
  String get gmExample2 => 'Draft-and-review crew for grant applications';

  @override
  String get gmExample3 => 'A squad that forecasts Q3 revenue';

  @override
  String get gmExample4 => 'Security review team for our PRs';

  @override
  String get gmThinkingTitle => 'Composing your team…';

  @override
  String get gmStepReadGoal => 'Reading your goal';

  @override
  String get gmStepScanStore => 'Scanning the agent store';

  @override
  String get gmStepMatch => 'Matching archetypes to sub-tasks';

  @override
  String get gmStepBalance => 'Balancing the roster';

  @override
  String get gmStepRoles => 'Writing each agent\'s role';

  @override
  String gmProposedTeam(Object p0) {
    return 'PROPOSED TEAM · $p0 AGENTS';
  }

  @override
  String gmSlot(Object p0) {
    return 'SLOT $p0';
  }

  @override
  String get gmHandoffLabel => 'Hand this team off to →';

  @override
  String get gmHandoffLegend => 'Legend workflow';

  @override
  String get gmHandoffMission => 'Mission';

  @override
  String get gmHandoffGuild => 'New Guild';

  @override
  String get gmRegenerate => 'Regenerate';

  @override
  String get gmStartOver => 'Start over';

  @override
  String get gmClarifyIntro => 'One quick question so the team fits.';

  @override
  String get gmClarifySkip => 'Skip';

  @override
  String gmClarifyAnswer(Object p0, Object p1) {
    return '$p0 $p1';
  }

  @override
  String get gmAccessCollection => 'In your collection';

  @override
  String gmAccessStore(Object p0) {
    return 'Store · $p0⚡';
  }

  @override
  String get gmAccessFree => 'Free';

  @override
  String gmTeamCount(Object p0) {
    return '$p0 agents';
  }

  @override
  String gmTeamCost(Object p0) {
    return 'about $p0⚡ per run';
  }

  @override
  String get gmTalkToTeam => 'Talk to the team';

  @override
  String get gmSaveAsParty => 'Save as Party';

  @override
  String gmSwapTitle(Object p0) {
    return 'Swap slot $p0';
  }

  @override
  String gmSwapReplacing(Object p0, Object p1) {
    return 'Replacing $p0 · $p1';
  }

  @override
  String get gmSwapSearchHint => 'Search your collection…';

  @override
  String gmSwapSameArchetype(Object p0) {
    return 'Same archetype · $p0';
  }

  @override
  String get gmSwapOther => 'Other agents';

  @override
  String gmSessionAgents(Object p0) {
    return '$p0 agents';
  }

  @override
  String guildRoomDirectAtName(Object name) {
    return 'Direct at $name';
  }

  @override
  String get legendImportTooltip =>
      'Import a workflow from n8n, Flowise or Langflow';

  @override
  String get legendOr => 'or';

  @override
  String get obsBackToLegend => 'Back to Tale';

  @override
  String get obsDecisionFailed => 'The decision was not recorded. Try again.';

  @override
  String get obsNotFound => 'Execution not found.';

  @override
  String get obsTraceTitle => 'EXECUTION TRACE';

  @override
  String get obsTimeline => 'TIMELINE';

  @override
  String get obsNoSteps => 'No steps recorded yet.';

  @override
  String get obsReject => 'Reject';

  @override
  String get agentNotFound => 'Agent not found.';

  @override
  String agentChatInputHint(Object name) {
    return 'Message $name…';
  }

  @override
  String get agentDetailForkFailed => 'Fork failed';

  @override
  String get agentDetailSaved => 'Saved to library';

  @override
  String get agentDetailSaveFailed => 'Could not save';

  @override
  String agentDetailForkFailedReason(Object reason) {
    return 'Fork failed: $reason';
  }

  @override
  String agentDetailForkCreated(Object label) {
    return 'Fork created: $label';
  }

  @override
  String agentDetailForkCreatedRemaining(Object label, Object count) {
    return 'Fork created: $label. $count forks remaining.';
  }

  @override
  String get agentDetailForkReasonWallet => 'sign in first';

  @override
  String get agentDetailForkReasonCredits => 'not enough credits';

  @override
  String get agentDetailForkReasonPurchase => 'purchase this agent first';

  @override
  String get agentDetailForkReasonRateLimit =>
      'rate limit reached, try again later';

  @override
  String get agentDetailForkReasonNetwork => 'network error';

  @override
  String get agentDetailLoadFailedTitle => 'Couldn\'t load this agent';

  @override
  String get agentDetailLoadFailedBody =>
      'The request didn\'t reach the server. Check your connection and try again.';

  @override
  String get agentDetailBackSemantic => 'Back to Store';

  @override
  String get missionsLoadFailedTitle => 'Couldn\'t load your runs';

  @override
  String get missionsLoadFailedBody =>
      'The run list request failed, so this may not reflect your actual missions. Try again.';

  @override
  String get toolsetLoadFailedTitle => 'Couldn\'t load this toolset';

  @override
  String get toolsetLoadFailedBody =>
      'The toolset request failed. Check your connection and try again.';

  @override
  String get agentDetailBackToStore => 'Back to Store';

  @override
  String get agentDetailNoReviews => 'No reviews yet.';

  @override
  String get agentDetailViewCreator => 'View creator →';

  @override
  String get agentDetailPromptProtected =>
      'Prompt is protected — fork to reveal';

  @override
  String agentDetailHelpfulCount(Object count) {
    return '$count helpful';
  }

  @override
  String get agentDetailNoSimilar => 'No similar agents yet.';

  @override
  String get agentDetailUse => 'Use this agent';

  @override
  String get agentDetailFork => 'Fork · 5⚡';

  @override
  String get agentDetailEditCard => 'Edit Card';

  @override
  String get agentDetailSavedState => 'In collection';

  @override
  String get agentDetailRemoved => 'Removed from collection';

  @override
  String get agentDetailRemoveFailed => 'Could not remove';

  @override
  String agentDetailForkedFrom(Object title) {
    return 'Forked from $title';
  }

  @override
  String get agentDetailUseLockedFork => 'Fork it to use your own copy';

  @override
  String get agentDetailUseLockedPurchase => 'Purchase required to use';

  @override
  String get agentDetailForkPaidHint => 'Purchase required to fork';

  @override
  String agentPriceCredits(String amount) {
    return '$amount cr';
  }

  @override
  String agentDetailBuy(String amount) {
    return 'Buy · $amount cr';
  }

  @override
  String get agentDetailBuyPlanned =>
      'Buying agents is coming soon. Until then, paid agents can be saved but not used or forked.';

  @override
  String get agentDetailConnectPrompt => 'Sign in to do that';

  @override
  String get agentDetailConnectAction => 'Connect';

  @override
  String get agentChatLocked =>
      'This agent is locked — fork or purchase it to chat.';

  @override
  String get agentChatError => 'Something went wrong. Please try again.';

  @override
  String get agentChatProviderUnavailable =>
      'The model provider is unavailable right now — please try again in a moment.';

  @override
  String agentChatToolUsed(Object tool) {
    return 'used $tool';
  }

  @override
  String agentChatToolFailed(Object tool) {
    return '$tool — the call failed';
  }

  @override
  String get agentDetailToolsMcpBadge => 'MCP';

  @override
  String agentDetailToolsMcpTooltip(Object slug) {
    return 'MCP toolset · $slug';
  }

  @override
  String get agentDetailToolsAdd => 'Add tool';

  @override
  String get agentDetailToolsManage => 'Manage tools';

  @override
  String get agentDetailToolsDone => 'Done';

  @override
  String get agentDetailToolsLoading => 'Loading MCP tools…';

  @override
  String get agentDetailToolsNone => 'No MCP toolsets granted yet.';

  @override
  String get agentDetailToolsLoadFailed => 'Couldn\'t load MCP tools.';

  @override
  String get agentDetailToolsRetry => 'Retry';

  @override
  String get cardEditorNotOwner => 'Only the creator can edit this agent.';

  @override
  String get cardEditorNotOwnerBody =>
      'Open the agent page to use or fork it instead.';

  @override
  String get cardEditorStale =>
      'A newer version of this agent exists on the server. Reload to continue — your unsaved edits are kept until you do.';

  @override
  String get cardEditorReload => 'Reload';

  @override
  String get libraryRemoveTitle => 'Remove from collection?';

  @override
  String libraryRemoveBody(Object title) {
    return '“$title” will be removed from your collection. Agents you created stay in the store.';
  }

  @override
  String get libraryRemoveConfirm => 'Remove';

  @override
  String libraryRemoveSemantic(Object title) {
    return 'Remove $title from collection';
  }

  @override
  String get libraryRemoveFailed => 'Could not remove from collection';

  @override
  String get agentCardFork => 'FORK';

  @override
  String get agentDetailStatSaves => 'Saves';

  @override
  String get agentDetailStatRuns => 'Runs';

  @override
  String get agentDetailStatRating => 'Rating';

  @override
  String get createEyebrow => 'AUTHOR A NEW AGENT';

  @override
  String get createTitle => 'Create Agent';

  @override
  String get createLivePreview => 'LIVE PREVIEW';

  @override
  String createDetected(Object label) {
    return 'Detected: $label';
  }

  @override
  String get createForging => 'Forging your agent…';

  @override
  String get createSpending => 'Spending 10⚡ · do not close';

  @override
  String get createDone => 'Agent Created!';

  @override
  String get createNotEnoughCredits =>
      'Not enough credits to create. You need 10⚡.';

  @override
  String get createTips => 'Tips for a great prompt';

  @override
  String get createLangchainMode => 'LangChain / n8n Mode';

  @override
  String get createLangchainDesc =>
      'Bind a model, chain type, and tools explicitly.';

  @override
  String createPromptStats(Object chars, Object lines) {
    return '$chars chars · $lines lines';
  }

  @override
  String createNameCounter(Object count) {
    return '$count/80';
  }

  @override
  String get createCostCredits => '10 credits';

  @override
  String createPromptTooShort(int min) {
    return 'Write at least $min characters of prompt to continue.';
  }

  @override
  String get createAgentFailed =>
      'Could not create the agent. Check your credits and prompt, then try again.';

  @override
  String get createScoreDenominator => '/100';

  @override
  String get createStepAnalyze => 'Analyze';

  @override
  String get createStepProfile => 'Profile';

  @override
  String get createStepAvatar => 'Avatar';

  @override
  String get createFineTune => 'Fine-tune';

  @override
  String get createViewAgent => 'View agent';

  @override
  String get createTopUp => 'Top up';

  @override
  String get createContinue => 'Continue →';

  @override
  String get createUseTemplate => 'Use template';

  @override
  String get createCta => 'Create Agent — 10⚡';

  @override
  String creditsAmount(String amount) {
    return '$amount⚡';
  }

  @override
  String get discoverEyebrow => 'DISCOVER';

  @override
  String get discoverSquadsBlurb =>
      'Community-made tester personas and squads. Browse, import, or publish your own.';

  @override
  String get discoverOpenLegend => 'Explore an example workflow';

  @override
  String get discoverNewMission => 'Explore an example workflow';

  @override
  String get discoverAll => 'All';

  @override
  String get discoverSortTrending => 'Trending';

  @override
  String get discoverSortMostSaved => 'Most saved';

  @override
  String get discoverSortNewest => 'Newest';

  @override
  String get discoverMySquad => 'My Squad';

  @override
  String get discoverTabAgents => 'Agents';

  @override
  String get discoverTabWorkflows => 'Shared workflows';

  @override
  String get discoverTabMissions => 'Task templates';

  @override
  String get discoverTabProvingGrounds => 'Proving Grounds';

  @override
  String get discoverAgentsTitle => 'Discover agents that do the work';

  @override
  String get discoverAgentsDesc =>
      'Reusable AI personas wired to real tools. Save, fork, or run any agent — usage metered on-chain.';

  @override
  String get discoverAgentsUnit => 'agents';

  @override
  String get discoverAgentsSearchHint =>
      'Search agents by name, tool, or archetype…';

  @override
  String get discoverWorkflowsTitle => 'Shared Tales';

  @override
  String get discoverWorkflowsDesc =>
      'Published Tales from the community. Open one to see its steps, then import or fork it.';

  @override
  String get discoverWorkflowsUnit => 'tales';

  @override
  String get discoverWorkflowsSearchHint => 'Search shared Tales…';

  @override
  String get discoverMissionsTitle => 'Mission marketplace';

  @override
  String get discoverMissionsDesc =>
      'Packaged, runnable automations published by the community. Import and run against your connectors.';

  @override
  String get discoverMissionsUnit => 'missions';

  @override
  String get discoverMissionsSearchHint => 'Search published missions…';

  @override
  String get discoverProvingTitle => 'Proving Grounds';

  @override
  String get discoverProvingUnit => 'squads';

  @override
  String get discoverProvingSearchHint => 'Search tester squads…';

  @override
  String get discoverErrorTitle => 'Could not reach the store';

  @override
  String get discoverErrorMessage =>
      'The registry did not respond. Check your connection and try again.';

  @override
  String get discoverRetryAction => 'Retry';

  @override
  String get discoverAgentsEmptyTitle => 'No agents match your filters';

  @override
  String get discoverAgentsEmptyMessage =>
      'Try clearing the archetype or rarity filters.';

  @override
  String get discoverAgentsEmptyAction => 'Clear filters';

  @override
  String get discoverWorkflowsEmptyTitle => 'No shared Tales yet';

  @override
  String get discoverWorkflowsEmptyMessage =>
      'Tales published by the community will appear here.';

  @override
  String get discoverMissionsEmptyTitle => 'No published missions yet';

  @override
  String get discoverMissionsEmptyMessage =>
      'Packaged automations shared by the community will appear here.';

  @override
  String get discoverProvingEmptyTitle => 'No tester squads yet';

  @override
  String get discoverProvingEmptyMessage =>
      'Community-published squads will appear here.';

  @override
  String get discoverTabGuilds => 'Guilds';

  @override
  String get discoverGuildsTitle => 'Guilds';

  @override
  String get discoverGuildsDesc =>
      'Teams that pool agents and people. Open one to see who is in it, then ask to join.';

  @override
  String get discoverGuildsUnit => 'guilds';

  @override
  String get discoverGuildsSearchHint => 'Search guilds…';

  @override
  String get discoverGuildsEmptyTitle => 'No guilds yet';

  @override
  String get discoverGuildsEmptyMessage =>
      'Guilds founded by the community will appear here.';

  @override
  String get discoverGuildsAction => 'Found a guild';

  @override
  String get discoverProvingPlannedTitle => 'Proving Grounds is on its way';

  @override
  String get discoverProvingPlannedMessage =>
      'Tester squads shared by the community will be listed here once squads can be published. Until then, run your own squad.';

  @override
  String get paperSheetUses => 'uses';

  @override
  String get paperSheetSaves => 'saves';

  @override
  String get paperSheetForks => 'forks';

  @override
  String get paperSheetSteps => 'steps';

  @override
  String get paperSheetMembers => 'members';

  @override
  String get paperSheetAgents => 'agents';

  @override
  String get paperSheetPrice => 'Price';

  @override
  String get paperSheetFree => 'Free';

  @override
  String paperSheetPerRun(Object credits) {
    return '$credits cr / run';
  }

  @override
  String get paperSheetTools => 'Tools';

  @override
  String get paperSheetCreator => 'Creator';

  @override
  String get paperSheetNoDescription => 'No description yet.';

  @override
  String get paperSheetUse => 'Use';

  @override
  String get paperSheetSave => 'Save';

  @override
  String get paperSheetSaved => 'Saved';

  @override
  String get paperSheetDetails => 'Details';

  @override
  String get paperSheetOpenTale => 'Open in Tale';

  @override
  String get paperSheetOpenGuild => 'Open guild';

  @override
  String paperSheetSigil(Object name) {
    return 'Sigil of $name';
  }

  @override
  String get settingsHintProjectName => 'CI pipeline';

  @override
  String get settingsHintOpenapiUrl => 'https://api.example.com/openapi.json';

  @override
  String get settingsHintBaseName => 'Internal Data Warehouse';

  @override
  String get settingsHintBaseUrl => 'https://dw.corp.internal:5432';

  @override
  String get settingsHintHosts => 'dw.corp.internal, metrics.corp.internal';

  @override
  String get phaseTagPlanned => 'Planned';

  @override
  String get phaseTagPlannedHint => 'Shows sample data. Not connected yet.';

  @override
  String get agentCardMine => 'MINE';

  @override
  String get agentCardNoDescription => 'No description yet';

  @override
  String get libraryOpen => 'Open';

  @override
  String get commonImport => 'Import';

  @override
  String missionCardEyebrow(Object steps) {
    return 'MISSION · $steps STEPS';
  }

  @override
  String get workflowCardEyebrow => 'WORKFLOW';

  @override
  String workflowCardNodes(Object nodes) {
    return '$nodes nodes';
  }

  @override
  String get crashTitle => 'Something went wrong';

  @override
  String get crashBody =>
      'This screen failed to load. Reloading usually fixes it.';

  @override
  String get crashDetails => 'Technical details';

  @override
  String get crashCopy => 'Copy diagnostics';

  @override
  String get crashReload => 'Reload';

  @override
  String get agentImageFailed => 'Sigil image generation failed';

  @override
  String get agentImageRetry => 'Retry sigil generation';

  @override
  String get agentImageRetryCostHint => 'Retrying costs 3 credits';

  @override
  String get assistantTitle => 'Dungeon Master';

  @override
  String get assistantOpenSemantics => 'Open Dungeon Master';

  @override
  String get assistantConnectPrompt => 'Sign in to chat with Dungeon Master.';

  @override
  String get assistantEmptyState =>
      'Ask about this page or continue in a project.';

  @override
  String get assistantInputHint => 'Message Dungeon Master…';

  @override
  String get assistantSendError => 'Something went wrong — try again.';

  @override
  String assistantToolRan(Object p0) {
    return 'Ran $p0';
  }

  @override
  String discoverTagFilter(Object tag) {
    return 'Tag: $tag';
  }

  @override
  String get searchSimilarHeading => 'SIMILAR RESULTS';

  @override
  String searchSimilarNoExactMatch(Object query) {
    return 'Nothing matched \"$query\" exactly. These are the closest cards by meaning.';
  }

  @override
  String get searchSimilarPartialPage =>
      'Fewer matches than a full page — these are related by meaning, not by an exact match.';

  @override
  String get searchDegradedWarning =>
      'Search is running in a limited mode right now — results may be less relevant than usual.';

  @override
  String get loreTitleKicker => 'Knowledge Base';

  @override
  String get loreTitle => 'Lore';

  @override
  String get loreSubtitle =>
      'Give your agents memory: upload documents, capture conversations, map what matters.';

  @override
  String get loreTabDocuments => 'Documents';

  @override
  String get loreTabMemory => 'Memory';

  @override
  String get loreTabMap => 'Map';

  @override
  String get loreNewBase => 'New Lore base';

  @override
  String get loreBaseName => 'Name';

  @override
  String get loreCreate => 'Create';

  @override
  String get loreCancel => 'Cancel';

  @override
  String get loreEmptyBases => 'No Lore bases yet';

  @override
  String get loreEmptyBasesHint =>
      'Create one, then add documents your agents can search.';

  @override
  String get loreEmptyDocs => 'No documents yet';

  @override
  String get loreEmptyDocsHint =>
      'Upload a file or paste text to build this base.';

  @override
  String get loreUpload => 'Upload file';

  @override
  String get lorePaste => 'Paste text';

  @override
  String get lorePasteTitle => 'Title';

  @override
  String get lorePasteBody => 'Text';

  @override
  String get loreAdd => 'Add';

  @override
  String get loreSearchHint => 'Search this Lore base';

  @override
  String get loreNoResults => 'No matches';

  @override
  String get loreDocStatusPending => 'Queued';

  @override
  String get loreDocStatusProcessing => 'Processing…';

  @override
  String get loreDocStatusReady => 'Ready';

  @override
  String get loreDocStatusFailed => 'Couldn\'t process';

  @override
  String loreChunkCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count sections',
      one: '1 section',
    );
    return '$_temp0';
  }

  @override
  String get loreDelete => 'Delete';

  @override
  String get loreComingSoon => 'Coming soon';

  @override
  String get loreMemoryEmptyTitle => 'No conversations yet';

  @override
  String get loreMemorySoon =>
      'An agent\'s memory fills in on its own — once it has a conversation, it appears here. There\'s nothing to create by hand.';

  @override
  String get loreMemorySessionsTitle => 'CONVERSATIONS';

  @override
  String get loreMemoryDistilledTitle => 'DISTILLED INSIGHTS';

  @override
  String loreMemoryTurns(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count turns',
      one: '1 turn',
    );
    return '$_temp0';
  }

  @override
  String get loreMapSoon =>
      'An interactive map of the people, places and ideas your agents have learned about.';

  @override
  String get loreMapEmptyTitle => 'No entities mapped yet';

  @override
  String get loreMapNoBasesTitle => 'Nothing to map yet';

  @override
  String get loreMapDiscoveryHint =>
      'Turn on Map tracking for a base from the Documents tab.';

  @override
  String get loreMapZeroEntitiesHint =>
      'Entities appear here once your agents\' conversations or documents mention people, places or things worth remembering.';

  @override
  String get loreEnableGraph => 'Show on Map';

  @override
  String get loreGraphEnabled => 'On Map';

  @override
  String get loreLoadFailedTitle => 'Couldn\'t load this';

  @override
  String get loreLoadFailedMessage =>
      'Something went wrong loading this. Check your connection and try again.';

  @override
  String get loreDocFailedGeneric => 'Couldn\'t process this file';

  @override
  String loreDocFailedDetails(Object error) {
    return 'Details: $error';
  }

  @override
  String get loreUploadFailed =>
      'Couldn\'t upload — check the file and try again.';

  @override
  String get loreActionFailed => 'Couldn\'t complete that. Try again.';

  @override
  String loreDocProcessingElapsed(int minutes) {
    return 'Processing for ${minutes}m';
  }

  @override
  String get loreFileIssueEmptyFilename => 'This file has no name.';

  @override
  String loreFileIssueUnsupportedType(Object ext) {
    return 'Unsupported file type ($ext).';
  }

  @override
  String get loreFileIssueEmptyFile => 'This file is empty.';

  @override
  String loreFileIssueTooLarge(Object sizeMb, Object limitMb) {
    return 'This file is $sizeMb MB — the limit is $limitMb MB.';
  }

  @override
  String get loreLayerFact => 'Fact';

  @override
  String get loreLayerScenario => 'Scenario';

  @override
  String get loreLayerCore => 'Core';

  @override
  String get loreLayerNote => 'Note';

  @override
  String get aiProviderAnthropic => 'Anthropic';

  @override
  String get aiProviderGemini => 'Gemini';

  @override
  String get aiProviderOpenAiCompat => 'OpenAI-compatible';

  @override
  String get settingsMyAiTab => 'My AI Provider';

  @override
  String get settingsMyAiEyebrow => 'BRING YOUR OWN KEY';

  @override
  String get settingsMyAiBlurb =>
      'Run your agent chats on your own Anthropic, Gemini or OpenAI-compatible key. The key is stored encrypted and is only ever shown masked.';

  @override
  String get settingsMyAiConnectWallet =>
      'Sign in to use your own AI provider.';

  @override
  String get settingsMyAiLoading => 'Loading your AI provider…';

  @override
  String get settingsMyAiLoadFailed => 'Couldn\'t load your AI provider.';

  @override
  String get settingsMyAiRetry => 'Retry';

  @override
  String settingsMyAiStatusActive(Object provider) {
    return 'Active — your agent chats run on your $provider key.';
  }

  @override
  String get settingsMyAiStatusPaused =>
      'Saved but switched off — agent chats use the platform model.';

  @override
  String get settingsMyAiStatusNone =>
      'Not set — agent chats use the platform model.';

  @override
  String get settingsMyAiProvider => 'Provider';

  @override
  String get settingsMyAiProviderPlatform => 'Platform default';

  @override
  String get settingsMyAiBaseUrl => 'Base URL';

  @override
  String get settingsMyAiBaseUrlFixed => 'Fixed for this provider.';

  @override
  String get settingsMyAiBaseUrlCompat =>
      'The OpenAI-compatible endpoint that serves /chat/completions.';

  @override
  String get settingsMyAiBaseUrlRequired =>
      'A base URL is required for this provider.';

  @override
  String get settingsMyAiApiKey => 'API key';

  @override
  String settingsMyAiApiKeyKeep(Object masked) {
    return 'Key set · $masked — leave blank to keep it.';
  }

  @override
  String settingsMyAiApiKeyEnter(Object provider) {
    return 'Paste your $provider API key.';
  }

  @override
  String get settingsMyAiApiKeyRequired => 'Enter an API key.';

  @override
  String get settingsMyAiModel => 'Model';

  @override
  String get settingsMyAiModelHelp =>
      'Pick a suggestion or type any model id. You can change it per chat too.';

  @override
  String get settingsMyAiEnabled => 'Use for my agent chats';

  @override
  String get settingsMyAiTest => 'Test';

  @override
  String settingsMyAiTestOk(int ms) {
    return 'Connected · $ms ms';
  }

  @override
  String get settingsMyAiTestFailed => 'Connection failed.';

  @override
  String get settingsMyAiSave => 'Save';

  @override
  String get settingsMyAiSaved => 'Your AI provider is saved';

  @override
  String get settingsMyAiSaveFailed => 'Couldn\'t save your AI provider.';

  @override
  String get settingsMyAiRemove => 'Remove';

  @override
  String get settingsMyAiRemoveTitle => 'Remove your AI provider?';

  @override
  String get settingsMyAiRemoveBody =>
      'Your stored key is deleted and agent chats go back to the platform model.';

  @override
  String get settingsMyAiRemoved => 'Your AI provider was removed';

  @override
  String get settingsMyAiRemoveFailed => 'Couldn\'t remove your AI provider.';

  @override
  String agentChatSourceUser(Object provider) {
    return 'Running on your $provider key';
  }

  @override
  String agentChatSourceUserModel(Object provider, Object model) {
    return 'Running on your $provider key · $model';
  }

  @override
  String get agentChatSourcePlatform => 'Platform model';

  @override
  String agentChatSourcePlatformModel(Object model) {
    return 'Platform model · $model';
  }

  @override
  String agentChatModelChip(Object model) {
    return 'Model: $model';
  }

  @override
  String get agentChatModelDefault => 'Default model';

  @override
  String get agentChatModelTitle => 'Model for this chat';

  @override
  String get agentChatModelBody =>
      'Sent with each message in this chat. Runs on your own provider key.';

  @override
  String get agentChatModelApply => 'Apply';

  @override
  String get loreTabSkills => 'Skills';

  @override
  String get loreTabCodeGraph => 'CodeGraph';

  @override
  String get loreTabApprovals => 'Approvals';

  @override
  String get loreApprovalsEmptyTitle => 'No approvals pending';

  @override
  String get loreApprovalsEmptyHint =>
      'New memory candidate entries requiring review will appear here.';

  @override
  String get loreApprove => 'Approve';

  @override
  String get loreReject => 'Reject';

  @override
  String get loreSkillsEmptyTitle => 'No skills defined';

  @override
  String get loreSkillsEmptyHint =>
      'Skills allow agents to reuse proven workflows and tool sequences.';

  @override
  String get loreNewSkill => 'New Skill';

  @override
  String get loreCodeEmptyTitle => 'No code symbols parsed';

  @override
  String get loreCodeEmptyHint =>
      'Ingest a code repository to map functions, types, and calls into memory.';

  @override
  String get agentDetailLoreSection => 'MEMORY & KNOWLEDGE (LORE)';

  @override
  String get agentDetailLoreBadge => 'LORE';

  @override
  String get agentDetailLoreAdd => 'Bind Memory / Lore';

  @override
  String get agentDetailLoreManage => 'Manage bindings';

  @override
  String get agentDetailLoreDone => 'Done';

  @override
  String get agentDetailLoreLoading => 'Loading bindings…';

  @override
  String get agentDetailLoreNone => 'No Memory Hub or Lore bound yet.';

  @override
  String get agentDetailLoreLoadFailed => 'Couldn\'t load Lore bindings.';

  @override
  String get agentDetailLoreRetry => 'Retry';

  @override
  String get agentDetailLoreModeAuto => 'Auto (Direct)';

  @override
  String get agentDetailLoreModeTool => 'Tool (On-demand)';

  @override
  String get agentDetailLoreModeReadOnly => 'Read Only';

  @override
  String get agentDetailLoreModeAppendOnly => 'Append Only';

  @override
  String get agentDetailLoreModeReadWrite => 'Read & Write';

  @override
  String get agentDetailLoreModeIsolated => 'Isolated';

  @override
  String get taleEyebrow => 'YOUR TALES';

  @override
  String get taleTitle => 'Tale';

  @override
  String get taleSubtitle =>
      'Build agent workflows, save them as Tales and run them any time.';

  @override
  String get taleNew => 'New Tale';

  @override
  String get taleTabTales => 'Tales';

  @override
  String get taleTabRuns => 'Runs';

  @override
  String get taleSearchHint => 'Search Tales';

  @override
  String get taleEmptyTitle => 'No Tales yet';

  @override
  String get taleEmptyBody =>
      'See how a saved workflow runs with a ready-to-use example.';

  @override
  String get taleNoMatchTitle => 'No Tales match your search';

  @override
  String get taleNoMatchBody => 'Try a different name or clear the search.';

  @override
  String get taleErrorTitle => 'Couldn\'t load your Tales';

  @override
  String get taleErrorBody => 'Check your connection and try again.';

  @override
  String get taleRunsEmptyTitle => 'No runs yet';

  @override
  String get taleRunsEmptyBody =>
      'Run a Tale and its executions will show up here.';

  @override
  String get taleOpen => 'Open';

  @override
  String get taleRun => 'Run';

  @override
  String get talePublish => 'Publish';

  @override
  String get taleUnpublish => 'Unpublish';

  @override
  String get taleDelete => 'Delete';

  @override
  String get taleDeleteTitle => 'Delete this Tale?';

  @override
  String get taleDeleteBody =>
      'This permanently removes the Tale and its saved versions.';

  @override
  String get taleDeleteFailed => 'Could not delete the Tale.';

  @override
  String get taleRunFailed => 'Could not start the run.';

  @override
  String taleNodeCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count steps',
      one: '1 step',
    );
    return '$_temp0';
  }

  @override
  String taleLastRun(String status) {
    return 'Last run: $status';
  }

  @override
  String get taleNeverRun => 'Never run';

  @override
  String get taleDraftName => 'Untitled Tale';

  @override
  String get taleNotFoundTitle => 'Tale not found';

  @override
  String get taleNotFoundBody =>
      'It may have been deleted, or you may not have access to it.';

  @override
  String get taleBackToTales => 'Back to Tales';

  @override
  String get taleClose => 'Close';

  @override
  String get taleNameHint => 'Tale name';

  @override
  String get taleDiscardTitle => 'Discard changes?';

  @override
  String get taleDiscard => 'Discard';

  @override
  String get taleRenameTitle => 'Rename Tale';

  @override
  String get profileEyebrow => 'CREATOR';

  @override
  String engineIntro(Object agent) {
    return 'The same agent — $agent — rendered three ways. The card frame, title, archetype tag, rarity badge, saves and creator stay identical; only the image region’s art style changes.';
  }

  @override
  String get engineEnginesLabel => 'Render engines';

  @override
  String get agentDetailStateEyebrow => 'AGENT';

  @override
  String agentDetailEyebrow(Object archetype, Object rarity) {
    return '$archetype · $rarity';
  }

  @override
  String get agentDetailSectionCapabilities => 'Capabilities';

  @override
  String get agentDetailSectionTools => 'Tools';

  @override
  String get agentDetailSectionPrompt => 'System prompt';

  @override
  String get agentDetailSectionReviews => 'Reviews';

  @override
  String get agentDetailSectionSimilar => 'Similar agents';

  @override
  String get agentChatEyebrow => 'AGENT CHAT';

  @override
  String agentChatOnlineStatus(Object archetype) {
    return '$archetype · Online';
  }

  @override
  String get createSubtitle =>
      'Describe what your agent should do. We analyze the prompt, assign an archetype and rarity, and generate a unique Sigil.';

  @override
  String get createPreviewFootnote =>
      'Archetype is detected from your prompt. Rarity, Sigil and the final card are minted when you create.';

  @override
  String get createStepAnalyzeNote => 'prompt intent';

  @override
  String get createStepProfileNote => 'archetype & rarity';

  @override
  String get createStepAvatarNote => 'Sigil emblem';

  @override
  String get createStepSaveNote => 'on-chain record';

  @override
  String get createStepBasicInfo => 'Basic Info';

  @override
  String get createStepPrompt => 'Prompt';

  @override
  String get createStepReview => 'Review';

  @override
  String get createFieldTitle => 'Title';

  @override
  String get createTitleHint => 'Migration Mage';

  @override
  String get createFieldDescription => 'Description';

  @override
  String get createFieldDescriptionNote => ' · optional but encouraged';

  @override
  String get createDescHint =>
      'A one-line summary buyers will see on the card.';

  @override
  String get createFieldCategory => 'Category';

  @override
  String get createFieldSystemPrompt => 'System prompt';

  @override
  String get createPromptHint => 'You are an expert that…';

  @override
  String get createTipsBody =>
      '• State the role and the single outcome it owns.\n• List the tools it may call and any guardrails.\n• Give one concrete example of input → action.';

  @override
  String get createFieldLlmModel => 'LLM model';

  @override
  String get createFieldChainType => 'Chain type';

  @override
  String get createFieldTools => 'Tools';

  @override
  String get createFieldSummary => 'Summary';

  @override
  String get createFieldQualityScore => 'Quality score';

  @override
  String createBoostIt(Object suggestion) {
    return 'Boost it: $suggestion';
  }

  @override
  String get createBalanceAfter => 'Balance after:';

  @override
  String get guildDetailEyebrow => 'GUILD';

  @override
  String get guildCreateEyebrow => 'NEW GUILD';

  @override
  String get guildCreateSectionIdentity => 'Identity';

  @override
  String get guildCreateSectionCapacity => 'Capacity';

  @override
  String get guildCreateSectionVisibility => 'Visibility';

  @override
  String get dungeonMasterSend => 'Send message';

  @override
  String get squadSectionPersonas => 'Personas';

  @override
  String get squadSectionSecurity => 'Security';

  @override
  String get squadSecurityNote =>
      'The adversary persona attacks your guardrails with injections, jailbreaks and SSRF-style URLs. Any finding it reports is a security issue, not a UX one.';

  @override
  String get squadSectionScorecard => 'Scorecard';

  @override
  String get obsTitle => 'Execution';

  @override
  String get obsSummary => 'Summary';

  @override
  String get obsStatDuration => 'Duration';

  @override
  String get obsStatCredits => 'Credits spent';

  @override
  String get obsStatSteps => 'Steps done';

  @override
  String get obsStepFailed => 'Failed';

  @override
  String get obsStepDone => 'Done';

  @override
  String get obsStepAwaiting => 'Awaiting';

  @override
  String get obsStatusAwaiting => 'Awaiting approval';

  @override
  String get obsPausedForApproval => 'Paused for approval';

  @override
  String get obsPausedLog => 'Paused for human approval before continuing.';

  @override
  String get obsStatusCompleted => 'Completed';

  @override
  String get obsStatusFailed => 'Failed';

  @override
  String get obsStatusRunning => 'Running';

  @override
  String get obsStartedJustNow => 'started just now';

  @override
  String obsStartedMinutesAgo(int count) {
    return 'started ${count}m ago';
  }

  @override
  String obsStartedHoursAgo(int count) {
    return 'started ${count}h ago';
  }

  @override
  String obsStartedDaysAgo(int count) {
    return 'started ${count}d ago';
  }

  @override
  String get obsApprove => 'Approve & continue';

  @override
  String loreCandidateLabel(String layer) {
    return 'Candidate · $layer';
  }

  @override
  String get loreChunkEdited => 'Edited';

  @override
  String get loreChunkSuperseded => 'Superseded';

  @override
  String get loreLayerField => 'Layer';

  @override
  String get loreSkillDescription => 'Description';

  @override
  String get loreSkillMarkdown => 'SKILL.md Markdown';

  @override
  String get loreSkillView => 'View SKILL.md';

  @override
  String get loreSkillAwaitingReview => 'Awaiting review';

  @override
  String get loreKindAll => 'All';

  @override
  String loreSymbolRefs(int count) {
    return '$count refs';
  }

  @override
  String get mcpBasesEyebrow => 'EMBASSY · MCP BASES';

  @override
  String get mcpBasesNotesSection => 'Notes';

  @override
  String get toolsetEyebrow => 'EMBASSY · TOOLSET';

  @override
  String get toolsetManageSection => 'Manage';

  @override
  String get reflexFilterAll => 'All';

  @override
  String get reflexFilterWebhook => 'Webhook';

  @override
  String get reflexFilterSchedule => 'Schedule';

  @override
  String get reflexFilterEvent => 'Event';

  @override
  String get reflexFilterOnChain => 'On-chain';

  @override
  String legendVersionRow(String version, String name) {
    return 'v$version · $name';
  }

  @override
  String legendDiffRenamed(String from, String to) {
    return 'Renamed: \"$from\" → \"$to\"';
  }

  @override
  String get legendNoVersionHistory =>
      'No version history yet — save a few times.';

  @override
  String legendAgoMinutes(int count) {
    return '${count}m ago';
  }

  @override
  String legendAgoHours(int count) {
    return '${count}h ago';
  }

  @override
  String legendAgoDays(int count) {
    return '${count}d ago';
  }

  @override
  String get legendImportIntro =>
      'Bring a workflow over from another builder. We map supported nodes to Legend equivalents and flag anything we can\'t translate.';

  @override
  String legendConnectedSnack(String from, String to) {
    return 'Connected · $from → $to';
  }

  @override
  String get legendEdgeSplitSnack => 'Connection split — condition node added';

  @override
  String legendImportedSnack(String name) {
    return 'Imported \"$name\" to your workflows';
  }

  @override
  String get settingsTabAppearance => 'Appearance';

  @override
  String get settingsTabNotifications => 'Notifications';

  @override
  String get settingsTabDeveloper => 'Developer';

  @override
  String get settingsDevTabMcp => 'MCP Bridge';

  @override
  String get settingsToolsetsEmptyTitle => 'No toolsets yet';

  @override
  String get settingsToolsetsEmptyBody =>
      'Import an OpenAPI spec or an MCP server above and it will show up here.';

  @override
  String get settingsDevTabOrchestration => 'Orchestration';

  @override
  String get settingsDevTabConnectors => 'Connectors';

  @override
  String get settingsDevTabAiConfig => 'AI Configuration';

  @override
  String get settingsConnectorFallbackName => 'Connector';

  @override
  String get walletSectionStatus => 'Status';

  @override
  String get walletSectionIdentity => 'Identity';

  @override
  String get walletSectionActivity => 'Activity';

  @override
  String get creditsLedgerLabel => 'Transactions';

  @override
  String get creditsActionCreate => 'Created agent';

  @override
  String get creditsActionFork => 'Forked agent';

  @override
  String get creditsActionForkRoyalty => 'Royalty: agent forked';

  @override
  String get creditsActionRegenerate => 'Regenerated image';

  @override
  String get creditsActionRegenerateRefund => 'Image regeneration refund';

  @override
  String get creditsActionToolCall => 'Tool call';

  @override
  String get creditsActionTopup => 'Credit top-up';

  @override
  String get creditsActionDevGrant => 'Developer grant';

  @override
  String get oauthConsentEyebrow => 'Connect an app';

  @override
  String oauthConsentTitle(String client) {
    return '$client wants to use your Agent Tale account';
  }

  @override
  String oauthConsentLede(String client) {
    return 'Approve only if you just started this from $client yourself.';
  }

  @override
  String get oauthConsentUnknownClient => 'An app';

  @override
  String get oauthConsentAppLabel => 'App';

  @override
  String get oauthConsentReturnLabel => 'Sends you back to';

  @override
  String get oauthConsentReturnThisDevice => 'An app on this computer';

  @override
  String get oauthConsentReturnRemote =>
      'A server on the internet. Make sure you recognise it.';

  @override
  String get oauthConsentAccountLabel => 'Account';

  @override
  String get oauthConsentDurationLabel => 'Access';

  @override
  String get oauthConsentDurationValue =>
      'Until you revoke it. If it goes unused for 30 days, it ends on its own.';

  @override
  String get oauthConsentGrantsHeading => 'What it will be able to do';

  @override
  String get oauthConsentGrantsIntro =>
      'Use Agent Tale\'s assistant tools on your behalf:';

  @override
  String get oauthConsentGrantAgents => 'Search, create and fork agents';

  @override
  String get oauthConsentGrantChat => 'Chat with agents';

  @override
  String get oauthConsentGrantLibrary => 'Manage your library';

  @override
  String get oauthConsentGrantCredits => 'Read your credit balance';

  @override
  String get oauthConsentGrantLegend => 'Run Legend workflows';

  @override
  String get oauthConsentGrantLore => 'Search your Lore and memory';

  @override
  String get oauthConsentGrantToolsets =>
      'Call the tools of the toolsets you have added (MCP connections, imported APIs)';

  @override
  String get oauthConsentCreditsWarning =>
      'This includes actions that spend your credits, such as creating agents or running workflows.';

  @override
  String get oauthConsentApprove => 'Approve';

  @override
  String get oauthConsentDeny => 'Deny';

  @override
  String get oauthConsentDecisionFailed =>
      'That didn\'t go through. Try again.';

  @override
  String get oauthConsentLoadFailed =>
      'Couldn\'t load this connection request.';

  @override
  String get oauthConsentLoadFailedDetail =>
      'Check your connection, then try again.';

  @override
  String get oauthConsentRetry => 'Try again';

  @override
  String get oauthConsentExpiredMessage => 'This link has expired.';

  @override
  String get oauthConsentExpiredDetail =>
      'It may have timed out or already been used. Start the connection again from Claude.';

  @override
  String oauthConsentApprovedTitle(String client) {
    return 'Done. You can return to $client.';
  }

  @override
  String oauthConsentDeniedTitle(String client) {
    return 'Denied. You can return to $client.';
  }

  @override
  String get oauthConsentDoneDetail =>
      'Sending you back now. If this tab stays open, you can close it.';

  @override
  String get settingsDevTabClaude => 'Claude';

  @override
  String get settingsClaudeConnectSection => 'Connect';

  @override
  String get settingsClaudeConnectLede =>
      'Use Agent Tale\'s tools from Claude Code or Claude Desktop.';

  @override
  String get settingsClaudeCopyCommand => 'Copy command';

  @override
  String get settingsClaudeCommandCopied => 'Command copied';

  @override
  String get settingsClaudeAuthStep =>
      'Then in Claude Code run /mcp → agenttale → Authenticate, and approve in the browser.';

  @override
  String get settingsClaudeDesktopNote =>
      'Claude Desktop: Settings → Connectors → Add custom connector, same URL.';

  @override
  String settingsClaudeApiKeyHint(String flag) {
    return 'Prefer an API key? Create one under API Keys and add $flag to the command.';
  }

  @override
  String get settingsClaudeAppsSection => 'Connected apps';

  @override
  String get settingsClaudeAppsEmpty => 'No apps connected yet.';

  @override
  String get settingsClaudeAppsError => 'Couldn\'t load your connected apps.';

  @override
  String get settingsClaudeAppsSignedOut =>
      'Sign in to see the apps connected to your account.';

  @override
  String settingsClaudeConnectedOn(String date) {
    return 'Connected $date';
  }

  @override
  String settingsClaudeLastUsed(String when) {
    return 'Last used $when';
  }

  @override
  String get settingsClaudeNotUsedYet => 'Not used yet';

  @override
  String get settingsClaudeJustNow => 'just now';

  @override
  String settingsClaudeMinutesAgo(int count) {
    return '${count}m ago';
  }

  @override
  String settingsClaudeHoursAgo(int count) {
    return '${count}h ago';
  }

  @override
  String settingsClaudeDaysAgo(int count) {
    return '${count}d ago';
  }

  @override
  String get settingsClaudeDisconnect => 'Disconnect';

  @override
  String settingsClaudeDisconnectTitle(String client) {
    return 'Disconnect $client?';
  }

  @override
  String settingsClaudeDisconnectBody(String client) {
    return '$client loses access right away and can\'t start new sessions. A token it already holds expires within an hour.';
  }

  @override
  String settingsClaudeDisconnected(String client) {
    return '$client disconnected';
  }

  @override
  String get settingsClaudeDisconnectFailed =>
      'Couldn\'t disconnect. Try again.';

  @override
  String get finterTailName => 'Finter Tail';

  @override
  String get finterTailSoon =>
      'Finter Tail is being built. Customers and campaigns will appear here.';

  @override
  String get navGroupApps => 'Apps';

  @override
  String get navFinterTail => 'Finter Tail';

  @override
  String get navEmbassy => 'Embassy';

  @override
  String finterSectionSoon(String section) {
    return '$section is being built. It will appear here when it is ready.';
  }

  @override
  String get finterBusinessNameLabel => 'Business name';

  @override
  String get finterBusinessNameRequired => 'Enter the business name.';

  @override
  String get finterCreateBusiness => 'Create business';

  @override
  String get finterCreateFailed => 'The business could not be created.';

  @override
  String get finterBranchCreateFailed => 'The branch could not be added.';

  @override
  String get finterYesterday => 'Yesterday';

  @override
  String get finterKpiRevenue => 'Revenue';

  @override
  String get finterKpiReceipts => 'Receipts';

  @override
  String get finterNoSales =>
      'No sales in this range yet. Connect your till to start.';

  @override
  String get finterSegmentAll => 'All';

  @override
  String get finterSegmentNew => 'New';

  @override
  String get finterSegmentRegular => 'Regular';

  @override
  String get finterSegmentVip => 'VIP';

  @override
  String get finterSegmentLost => 'Lost';

  @override
  String get finterSegmentOneTime => 'One-time';

  @override
  String get finterCustomersEmpty =>
      'No customers yet. Card payments create them as sales come in.';

  @override
  String get finterCustomerVisitsLabel => 'Visits';

  @override
  String get finterCustomerLastSeenLabel => 'Last seen';

  @override
  String get finterCustomerFirstSeen => 'First seen';

  @override
  String get finterCustomerSpend => 'Total spend';

  @override
  String get finterRange7 => '7 days';

  @override
  String get finterRange30 => '30 days';

  @override
  String get finterSalesTopProducts => 'Top products';

  @override
  String finterProductUnknown(int id) {
    return 'Product #$id';
  }

  @override
  String get finterSettingsBusiness => 'Business';

  @override
  String get finterSettingsTimezone => 'Time zone';

  @override
  String get finterSettingsDayStart => 'Business day starts';

  @override
  String get finterSettingsBranches => 'Branches';

  @override
  String get finterSettingsBranchesEmpty => 'No branches yet.';

  @override
  String get finterSettingsMembers => 'Team';

  @override
  String get finterRoleOwner => 'Owner';

  @override
  String get finterRoleManager => 'Manager';

  @override
  String get finterRoleCashier => 'Cashier';

  @override
  String get shellMainNav => 'Main menu';

  @override
  String get shellBrandWordmark => 'Agent Tale';

  @override
  String get shellBrandByline => 'BY TAIL & TALE';

  @override
  String get shellBrandMonogram => 'AT';

  @override
  String get shellSearchLabel => 'Search or go to';

  @override
  String get shellSearchShortcut => 'Ctrl K';

  @override
  String get shellSearchSemantics => 'Search or go to (Ctrl K)';

  @override
  String get shellCollapseMenu => 'Collapse menu';

  @override
  String get shellExpandMenu => 'Expand menu';

  @override
  String shellNavPlannedSemantics(String label) {
    return '$label, planned';
  }

  @override
  String shellNavBadgeSemantics(String label, int count) {
    return '$label, $count pending';
  }

  @override
  String shellCreditsAmount(String credits) {
    return '$credits CR';
  }

  @override
  String shellAccountSemantics(String name, String credits) {
    return 'Account: $name, $credits CR';
  }

  @override
  String get shellAccountMenu => 'Account';

  @override
  String shellWalletNetwork(String wallet) {
    return '$wallet · Monad';
  }

  @override
  String get shellPublicProfile => 'Public profile';

  @override
  String get shellAssistantLabel => 'DUNGEON MASTER';

  @override
  String get shellAssistantOpen => 'Open Dungeon Master';

  @override
  String get shellAssistantClose => 'Close Dungeon Master';

  @override
  String get finterShellBrand => 'Finter Tail';

  @override
  String get finterShellByline => 'BY TAIL & TALE';

  @override
  String get finterShellHome => 'Finter Tail home';

  @override
  String get finterShellMenu => 'Finter Tail menu';

  @override
  String get finterShellBack => 'Agent Tale';

  @override
  String get finterShellBackLabel => 'Back to Agent Tale';

  @override
  String get finterShellGroupDaily => 'DAILY';

  @override
  String get finterShellGroupSetup => 'SETUP';

  @override
  String get finterShellNavToday => 'Today';

  @override
  String get finterShellNavCustomers => 'Customers';

  @override
  String get finterShellNavCampaigns => 'Campaigns';

  @override
  String get finterShellNavSales => 'Sales';

  @override
  String get finterShellNavAgent => 'Agent';

  @override
  String get finterShellNavTill => 'Till card';

  @override
  String get finterShellNavSettings => 'Settings';

  @override
  String get finterShellNavDevices => 'Devices';

  @override
  String get finterShellNavBusinesses => 'Businesses';

  @override
  String finterShellBadgeDecisions(String section, int count) {
    return '$section, $count offers waiting';
  }

  @override
  String finterShellBadgeLive(String section, int count) {
    return '$section, $count campaigns live';
  }

  @override
  String finterShellBranch(String branch) {
    return '$branch branch';
  }

  @override
  String finterShellBusinessCard(String name, String branch) {
    return 'Business: $name, $branch branch. Switch business';
  }

  @override
  String finterShellBusinessCardNoBranch(String name) {
    return 'Business: $name. Switch business';
  }

  @override
  String finterShellTillConnected(String till) {
    return '$till online';
  }

  @override
  String finterShellTillOffline(String till) {
    return '$till offline';
  }

  @override
  String finterShellLastReceipt(String time) {
    return 'LAST SALE $time';
  }

  @override
  String finterShellTillCard(String status, String time) {
    return '$status, last receipt $time. Open devices';
  }

  @override
  String get finterShellSection => 'Section';

  @override
  String get finterStateDownTitle => 'Finter can\'t be reached right now';

  @override
  String get finterStateDownBody =>
      'Your data is safe; only the screen couldn\'t load. The till keeps issuing receipts, and the cards come back once the connection does.';

  @override
  String get finterStateDevKicker => 'FOR DEVELOPERS';

  @override
  String finterStateDevHint(String profile) {
    return 'finter-service didn\'t respond. Start the stack with the $profile profile and try again.';
  }

  @override
  String get finterStateRetry => 'Try again';

  @override
  String get finterStateBack => 'Back to Agent Tale';

  @override
  String finterStateAutoRetry(int seconds) {
    return 'Retrying by itself in $seconds s';
  }

  @override
  String get finterStateFailedTitle => 'Finter data couldn\'t be loaded';

  @override
  String get finterStateFailedBody =>
      'Try again in a moment. If it keeps happening, the service log says why.';

  @override
  String get finterStateSectionFailed => 'This part couldn\'t be loaded.';

  @override
  String get finterStateLoading => 'Loading';

  @override
  String get finterStateSignInTitle => 'Sign in to look at your till';

  @override
  String get finterStateSignInBody =>
      'No wallet needed. Sign in with your Agent Tale account or your email.';

  @override
  String get finterStateSignInGoogle => 'Continue with Google';

  @override
  String get finterStateSignInEmail => 'Continue with email';

  @override
  String get finterStateSignInWallet => 'Connect a wallet';

  @override
  String get finterStateNoBizTitle => 'Add your business';

  @override
  String get finterStateNoBizBody =>
      'Finter works per business. A name and a type are enough; you connect the till in the next step.';

  @override
  String get finterStateNoBizName => 'Business name';

  @override
  String get finterStateNoBizNameHint => 'e.g. Selin\'s Cafe';

  @override
  String get finterStateNoBizNameRequired => 'Enter the business name.';

  @override
  String get finterStateNoBizType => 'Business type';

  @override
  String get finterStateNoBizTypeHelp =>
      'The type sets the product categories and the language of the suggestions.';

  @override
  String get finterStateBizTypeCafe => 'Cafe';

  @override
  String get finterStateBizTypeBakery => 'Bakery';

  @override
  String get finterStateBizTypeMarket => 'Grocery';

  @override
  String get finterStateBizTypeRestaurant => 'Restaurant';

  @override
  String get finterStateNoBizCreate => 'Create the business';

  @override
  String get finterStateNoBizFailed => 'The business couldn\'t be created.';

  @override
  String get finterStateStep1Title => 'Add your business';

  @override
  String get finterStateStep1Body => 'Name, type, time zone.';

  @override
  String get finterStateStep2Title => 'Connect your till';

  @override
  String get finterStateStep2Body =>
      'Open Finter on the Android ÖKC device and enter the code.';

  @override
  String get finterStateStep3Title => 'Let the first receipts come in';

  @override
  String get finterStateStep3Body =>
      'Suggestions get stronger with six weeks of data; sales show up right away.';

  @override
  String get finterStateEmptyTitle =>
      'Till connected, waiting for the first receipt';

  @override
  String get finterStateEmptyBody =>
      'Revenue and receipt count appear here after your first sale. Customers come with card payments, suggestions with a few weeks of data.';

  @override
  String get finterStateEmptyBusiness => 'Business created';

  @override
  String finterStateEmptyTill(String till) {
    return '$till connected';
  }

  @override
  String get finterStateEmptyReceipt => 'First receipt';

  @override
  String get finterStateEmptyWaiting => 'waiting';

  @override
  String get finterCustomersTitle => 'Customers';

  @override
  String get finterCustomersLede =>
      'Every customer who pays by card shows up under an alias. You see who comes how often; not even Finter knows who they are.';

  @override
  String get finterCampaignsTitle => 'Campaigns';

  @override
  String get finterCampaignsLede =>
      'Every campaign is measured for 14 days. What works stays; what doesn\'t switches itself off.';

  @override
  String get finterSalesTitle => 'Sales';

  @override
  String get finterSalesLede =>
      'Revenue by day, hour and product. Cash is included.';

  @override
  String get finterAgentTitle => 'Agent';

  @override
  String get finterAgentLede =>
      'Ask about your receipts and set the limits the suggestions stay within.';

  @override
  String get finterTillTitle => 'Till card';

  @override
  String get finterTillLede =>
      'The card the cashier sees before taking payment. One sentence, one button; ignored, it closes in 8 seconds.';

  @override
  String get finterDevicesTitle => 'Devices';

  @override
  String get finterDevicesLede =>
      'The tills your receipts come from and the tablet you approve decisions on.';

  @override
  String get finterBusinessesTitle => 'Businesses';

  @override
  String get finterBusinessesLede =>
      'Pick which business and branch you\'re looking at. Every page opens for the branch you pick.';

  @override
  String get finterSettingsTitle => 'Settings';

  @override
  String get finterSettingsLede => 'Business details, team and privacy.';

  @override
  String get finterAgentTabsLabel => 'Agent sections';

  @override
  String get finterAgentTabChat => 'Chat';

  @override
  String get finterAgentTabRules => 'Rules';

  @override
  String get finterAgentTabNotes => 'Lesson notes';

  @override
  String get finterAgentAddToToday => 'Add to Today as a decision';

  @override
  String get finterAgentShowMath => 'Show the math';

  @override
  String get finterAgentHideMath => 'Hide the math';

  @override
  String get finterAgentComposerLabel => 'Ask the agent';

  @override
  String get finterAgentComposerHint => 'Ask about your receipts';

  @override
  String get finterAgentSend => 'Send';

  @override
  String get finterAgentOfflineReply =>
      'I\'ve noted your question. The answer will appear here once the agent is connected to this business\'s receipts.';

  @override
  String get finterAgentLimitsTitle => 'Limits';

  @override
  String get finterAgentMaxDiscount => 'Highest discount';

  @override
  String get finterAgentMaxDiscountDesc =>
      'No suggestion above this rate is ever made.';

  @override
  String get finterAgentDailyCap => 'Daily decision limit';

  @override
  String get finterAgentDailyCapDesc =>
      'The most suggestions you get in one day.';

  @override
  String get finterAgentSnooze => 'Wait after a no';

  @override
  String get finterAgentSnoozeDesc =>
      'A topic you turn down won\'t come back for this long.';

  @override
  String finterAgentPercent(int value) {
    return '$value%';
  }

  @override
  String finterAgentCards(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count cards',
      one: '1 card',
    );
    return '$_temp0';
  }

  @override
  String finterAgentDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count days',
      one: '1 day',
    );
    return '$_temp0';
  }

  @override
  String finterAgentDecrease(String name) {
    return 'Decrease $name';
  }

  @override
  String finterAgentIncrease(String name) {
    return 'Increase $name';
  }

  @override
  String get finterAgentMorningRound => 'Morning round';

  @override
  String get finterAgentMorningRoundDesc =>
      'At this time the agent reads the receipts and prepares the day\'s decisions.';

  @override
  String get finterAgentMorningRoundLabel => 'Morning round time';

  @override
  String get finterAgentFamiliesTitle => 'Campaigns it may suggest';

  @override
  String get finterAgentFamilyBasket => 'Basket completion';

  @override
  String get finterAgentFamilyBasketDesc =>
      'The item missing from the basket at hand';

  @override
  String get finterAgentFamilySecond => 'Second item';

  @override
  String get finterAgentFamilySecondDesc =>
      'A discounted add-on to a one-item basket';

  @override
  String get finterAgentFamilyQuiet => 'Quiet hour';

  @override
  String get finterAgentFamilyQuietDesc => 'A timed discount for empty hours';

  @override
  String get finterAgentFamilyWinBack => 'Win back';

  @override
  String get finterAgentFamilyWinBackDesc =>
      'For a customer who hasn\'t come in a long time';

  @override
  String get finterAgentFamilyThanks => 'Thank you';

  @override
  String get finterAgentFamilyThanksDesc =>
      'A treat for your most valuable customers';

  @override
  String get finterAgentFamilyCross => 'Cross';

  @override
  String get finterAgentFamilyCrossDesc =>
      'A shared coupon with a neighbouring business · off in the pilot';

  @override
  String finterAgentFamilySwitch(String name) {
    return 'Suggest $name';
  }

  @override
  String get finterAgentNotesIntro =>
      'The lesson the agent took from each finished campaign. Later suggestions are shaped by these.';

  @override
  String get finterAgentNotePermanent => 'Permanent';

  @override
  String get finterAgentNoteClosed => 'Closed';

  @override
  String get finterAgentNoteNarrowed => 'Narrowed';

  @override
  String get finterTillPreviewLabel => 'Till screen preview';

  @override
  String finterTillCashier(String name) {
    return 'Cashier · $name';
  }

  @override
  String finterTillOrder(String number) {
    return 'Order #$number';
  }

  @override
  String finterTillQuantity(int count) {
    return '$count×';
  }

  @override
  String get finterTillEmptyValue => '—';

  @override
  String get finterTillFinterTag => 'FINTER';

  @override
  String get finterTillSubtotal => 'Subtotal';

  @override
  String get finterTillTotal => 'Total';

  @override
  String get finterTillCash => 'Cash';

  @override
  String get finterTillCard => 'Card';

  @override
  String finterTillCountdown(int seconds) {
    return '$seconds s';
  }

  @override
  String get finterTillSkip => 'Skip';

  @override
  String get finterTillUndo => 'Undo';

  @override
  String get finterTillClosedTitle => 'Card closed';

  @override
  String get finterTillClosedBody =>
      'It won\'t show again for this basket; the no was noted for the agent.';

  @override
  String get finterTillShowAgain => 'Show the card again';

  @override
  String get finterTillCardsTitle => 'Cards on the till';

  @override
  String finterTillShownToday(String count) {
    return '$count shown today';
  }

  @override
  String finterTillAccepted(String count) {
    return '$count accepted';
  }

  @override
  String get finterTillWhen => 'When the card appears';

  @override
  String get finterTillWhenBeforePay => 'Before the pay key';

  @override
  String get finterTillWhenFirstScan => 'When the first item is scanned';

  @override
  String get finterTillAutoClose => 'Closes by itself';

  @override
  String finterTillAutoCloseSeconds(int seconds) {
    return '$seconds seconds';
  }

  @override
  String get finterTillAutoCloseNever => 'Never';

  @override
  String finterTodayGreeting(String part, String name) {
    String _temp0 = intl.Intl.selectLogic(
      part,
      {
        'morning': 'Good morning',
        'day': 'Good afternoon',
        'evening': 'Good evening',
        'other': 'Hello',
      },
    );
    return '$_temp0, $name';
  }

  @override
  String finterTodayGreetingAnon(String part) {
    String _temp0 = intl.Intl.selectLogic(
      part,
      {
        'morning': 'Good morning',
        'day': 'Good afternoon',
        'evening': 'Good evening',
        'other': 'Hello',
      },
    );
    return '$_temp0';
  }

  @override
  String finterTodayLedeReceipts(
      String receipts, int decisions, String decisionsWord) {
    String _temp0 = intl.Intl.pluralLogic(
      decisions,
      locale: localeName,
      other: '$decisionsWord decisions',
      one: 'one decision',
    );
    return 'Yesterday $receipts receipts were issued. On its morning round the agent prepared $_temp0; nothing you don\'t approve reaches the till.';
  }

  @override
  String finterTodayLedeAgent(int decisions, String decisionsWord) {
    String _temp0 = intl.Intl.pluralLogic(
      decisions,
      locale: localeName,
      other: '$decisionsWord decisions',
      one: 'one decision',
    );
    return 'On its morning round the agent prepared $_temp0; nothing you don\'t approve reaches the till.';
  }

  @override
  String finterTodayCountWord(String count) {
    String _temp0 = intl.Intl.selectLogic(
      count,
      {
        '1': 'one',
        '2': 'two',
        '3': 'three',
        '4': 'four',
        '5': 'five',
        '6': 'six',
        '7': 'seven',
        '8': 'eight',
        '9': 'nine',
        'other': '$count',
      },
    );
    return '$_temp0';
  }

  @override
  String get finterTodayOpenSales => 'Open sales';

  @override
  String get finterTodayKpiRevenueSub => 'cash included';

  @override
  String get finterTodayKpiAvgBasket => 'Average basket';

  @override
  String get finterTodayKpiCardCash => 'Card / cash';

  @override
  String finterTodayPercent(int value) {
    return '$value%';
  }

  @override
  String finterTodayCardShareAria(int card, int cash) {
    return 'Card $card percent, cash $cash percent';
  }

  @override
  String get finterTodayDecisionsTitle => 'Today\'s decisions';

  @override
  String get finterTodayEvidence => 'EVIDENCE';

  @override
  String get finterTodayApprove => 'Approve';

  @override
  String get finterTodayNotNow => 'Not now';

  @override
  String get finterTodayUndo => 'Undo';

  @override
  String get finterTodayDismissed => 'No card on this topic for seven days.';

  @override
  String get finterTodayRunningTitle => 'Running at the till';

  @override
  String get finterTodayAll => 'All';

  @override
  String finterTodayMeasureDay(int day, int total) {
    return 'MEASURING DAY $day/$total';
  }

  @override
  String get finterTodayRoundTitle => 'The agent\'s morning round';

  @override
  String get finterTodayGoToAgent => 'Go to the agent';

  @override
  String get finterCustomersSearchHint => 'Search like #A7';

  @override
  String get finterCustomersSearchLabel => 'Search pseudonyms';

  @override
  String get finterCustomersPrivacy =>
      'The card number is masked on the device; Finter only receives the pseudonym and what the receipt says. Cash payments count in sales but never create a customer profile.';

  @override
  String get finterCustomersSegmentGroup => 'Segment';

  @override
  String get finterCustomersColAlias => 'ID';

  @override
  String get finterCustomersColSegment => 'SEGMENT';

  @override
  String get finterCustomersColVisits => 'VISITS';

  @override
  String get finterCustomersColLastSeen => 'LAST SEEN';

  @override
  String get finterCustomersColSpend => 'SPEND';

  @override
  String finterCustomersRowAria(
      String alias, String segment, int visits, String last) {
    String _temp0 = intl.Intl.pluralLogic(
      visits,
      locale: localeName,
      other: '$visits visits',
      one: '1 visit',
    );
    return '$alias, $segment, $_temp0, last $last';
  }

  @override
  String finterCustomersShown(int shown, int total) {
    return 'Showing $shown · $total in total';
  }

  @override
  String get finterCustomersNoMatch => 'No customer matches this search.';

  @override
  String get finterCustomersDetailLabel => 'Customer details';

  @override
  String get finterCustomersShared =>
      'Two people may be sharing this card: there are two separate habits, morning and evening. No personal campaign is sent.';

  @override
  String get finterCustomersAvgGap => 'Average interval';

  @override
  String get finterCustomersAvgBasket => 'Average basket';

  @override
  String finterCustomersGapDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count days',
      one: '1 day',
    );
    return '$_temp0';
  }

  @override
  String get finterCustomersSingleVisit => 'single visit';

  @override
  String get finterCustomersUsualHours => 'USUAL HOURS';

  @override
  String finterCustomersHoursAria(String hours) {
    return 'Visits most often at: $hours';
  }

  @override
  String get finterCustomersHoursNone => 'No usual hours yet';

  @override
  String get finterCustomersFav => 'OFTEN BUYS';

  @override
  String get finterCustomersCtaCampaigns => 'Go to campaigns';

  @override
  String get finterCustomersCtaToday => 'See the card in Today';

  @override
  String get finterCustomersCtaSuggest => 'Suggest a campaign';

  @override
  String finterCustomersSeenToday(String time) {
    return 'Today $time';
  }

  @override
  String get finterCustomersSeenYesterday => 'Yesterday';

  @override
  String finterCustomersSeenDaysAgo(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count days ago',
      one: '1 day ago',
    );
    return '$_temp0';
  }

  @override
  String finterCustomersDate(DateTime date) {
    final intl.DateFormat dateDateFormat = intl.DateFormat.MMMMd(localeName);
    final String dateString = dateDateFormat.format(date);

    return '$dateString';
  }

  @override
  String get finterCustomersUnknown => '—';

  @override
  String get finterCampaignsNew => 'Write your own campaign';

  @override
  String get finterCampaignsTabsLabel => 'Campaign status';

  @override
  String get finterCampaignsTabLive => 'Live';

  @override
  String get finterCampaignsTabWaiting => 'Waiting';

  @override
  String get finterCampaignsTabDone => 'Finished';

  @override
  String get finterCampaignsEmpty => 'No campaigns here yet.';

  @override
  String get finterCampaignsDetailLabel => 'Campaign details';

  @override
  String get finterCampaignsFamily => 'Type';

  @override
  String get finterCampaignsWhere => 'Where';

  @override
  String get finterCampaignsMeasure => 'Measurement';

  @override
  String get finterCampaignsProgress => 'Measurement progress';

  @override
  String finterCampaignsDay(int day) {
    return '$day / 14 days';
  }

  @override
  String get finterCampaignsNotStarted => 'Not started';

  @override
  String get finterCampaignsStatusLive => 'Live';

  @override
  String get finterCampaignsStatusAwaiting => 'Awaiting approval';

  @override
  String get finterCampaignsStatusQueued => 'Queued';

  @override
  String get finterCampaignsStatusPlanned => 'Planned';

  @override
  String get finterCampaignsStatusPermanent => 'Made permanent';

  @override
  String get finterCampaignsStatusClosed => 'Closed';

  @override
  String get finterCampaignsStatusPaused => 'Paused';

  @override
  String get finterCampaignsActPause => 'Pause';

  @override
  String get finterCampaignsActResume => 'Resume';

  @override
  String get finterCampaignsActViewAtTill => 'See at the till';

  @override
  String get finterCampaignsActDecideToday => 'Decide in Today';

  @override
  String get finterCampaignsActPreview => 'Preview';

  @override
  String get finterCampaignsActOpenLesson => 'Open the lesson note';

  @override
  String get finterCampaignsActRetry => 'Try again';

  @override
  String get finterSalesRangeLabel => 'Date range';

  @override
  String get finterSalesSummaryLabel => 'Summary';

  @override
  String get finterSalesKpiRevenue => 'Revenue';

  @override
  String get finterSalesKpiReceipts => 'Receipts';

  @override
  String get finterSalesKpiAvgBasket => 'Average basket';

  @override
  String get finterSalesKpiCardShare => 'Card share';

  @override
  String finterSalesSpanDay(int day, String month) {
    return '$month $day';
  }

  @override
  String finterSalesSpanSame(int from, int to, String month) {
    return '$month $from–$to';
  }

  @override
  String finterSalesSpanCross(
      int from, String fromMonth, int to, String toMonth) {
    return '$fromMonth $from – $toMonth $to';
  }

  @override
  String get finterSalesMonth1 => 'January';

  @override
  String get finterSalesMonth2 => 'February';

  @override
  String get finterSalesMonth3 => 'March';

  @override
  String get finterSalesMonth4 => 'April';

  @override
  String get finterSalesMonth5 => 'May';

  @override
  String get finterSalesMonth6 => 'June';

  @override
  String get finterSalesMonth7 => 'July';

  @override
  String get finterSalesMonth8 => 'August';

  @override
  String get finterSalesMonth9 => 'September';

  @override
  String get finterSalesMonth10 => 'October';

  @override
  String get finterSalesMonth11 => 'November';

  @override
  String get finterSalesMonth12 => 'December';

  @override
  String finterSalesPercent(int value) {
    return '$value%';
  }

  @override
  String finterSalesCashSub(String amount) {
    return 'cash $amount';
  }

  @override
  String get finterSalesByDayTitle => 'Revenue by day';

  @override
  String get finterSalesByHourTitle => 'Receipts by hour';

  @override
  String get finterSalesKickerWeek => 'LAST 7 DAYS';

  @override
  String get finterSalesKicker30 => 'LAST 30 DAYS';

  @override
  String get finterSalesKickerDay => 'YESTERDAY';

  @override
  String get finterSalesDayMon => 'Mon';

  @override
  String get finterSalesDayTue => 'Tue';

  @override
  String get finterSalesDayWed => 'Wed';

  @override
  String get finterSalesDayThu => 'Thu';

  @override
  String get finterSalesDayFri => 'Fri';

  @override
  String get finterSalesDaySat => 'Sat';

  @override
  String get finterSalesDaySun => 'Sun';

  @override
  String finterSalesBarValue(String value) {
    return '₺${value}K';
  }

  @override
  String finterSalesDaysAria(String list) {
    return 'Revenue for the last 7 days, in lira: $list';
  }

  @override
  String finterSalesHoursAria(String hour, int count) {
    return 'Receipts per hour. Busiest: $hour with $count receipts.';
  }

  @override
  String finterSalesHourTip(String hour, int count) {
    return '$hour · $count receipts';
  }

  @override
  String get finterSalesQuietLegend => 'Under P25, quiet slot';

  @override
  String finterSalesQuietNote(String from, String to) {
    return '$from–$to: staff is in, the till is empty.';
  }

  @override
  String get finterSalesColProduct => 'PRODUCT';

  @override
  String get finterSalesColDepartment => 'DEPARTMENT';

  @override
  String get finterSalesColQty => 'QTY';

  @override
  String get finterSalesColRevenue => 'REVENUE';

  @override
  String get finterDevicesPairAction => 'Pair new device';

  @override
  String get finterDevicesPairTitle =>
      'Open Finter on the device and enter this code';

  @override
  String get finterDevicesPairStep1 =>
      'On the till tablet, open Finter Tail\'s till page in the browser and add it to the home screen.';

  @override
  String get finterDevicesPairStep2 =>
      'Tap \"Pair this tablet\" and type the code.';

  @override
  String get finterDevicesPairStep3 =>
      'Once the device shows up in this list, ring the first receipt.';

  @override
  String finterDevicesPairValid(int minutes) {
    return 'Valid for $minutes minutes';
  }

  @override
  String get finterDevicesListLabel => 'Connected devices';

  @override
  String get finterDevicesLastSignal => 'Last signal';

  @override
  String get finterDevicesConnected => 'Connected';

  @override
  String get finterDevicesOffline => 'Offline';

  @override
  String finterDevicesOptions(String name) {
    return '$name options';
  }

  @override
  String get finterDevicesCloudTitle => 'Hugin Cloud Link';

  @override
  String get finterDevicesCloudBody =>
      'Receipts arrive within a minute of being rung. If the link drops, past receipts stay but till cards stop.';

  @override
  String finterDevicesCloudStatus(String time) {
    return 'Connected · $time';
  }

  @override
  String get finterDevicesResync => 'Resync';

  @override
  String get finterBusinessesAdd => 'Add business';

  @override
  String finterBusinessesKindBranches(String kind, int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count branches',
      one: '1 branch',
    );
    return '$kind · $_temp0';
  }

  @override
  String get finterBusinessesOpen => 'Open';

  @override
  String get finterBusinessesAddBranch => 'Add branch';

  @override
  String get finterSettingsTabsLabel => 'Settings sections';

  @override
  String get finterSettingsTabPrivacy => 'Privacy';

  @override
  String get finterSettingsBusinessType => 'Business type';

  @override
  String get finterSettingsDayStartHelp =>
      'Receipts after midnight count toward the previous day.';

  @override
  String get finterSettingsCancel => 'Cancel';

  @override
  String get finterSettingsSave => 'Save';

  @override
  String get finterSettingsBranchAdd => 'Add branch';

  @override
  String get finterSettingsBranchDefault => 'DEFAULT';

  @override
  String get finterSettingsMemberInvite => 'Invite to team';

  @override
  String get finterSettingsScopeAll => 'All branches';

  @override
  String get finterSettingsPrivacyWarning =>
      'Personal campaigns (win-back, thank-you) stay off until the privacy notice is approved. Basket campaigns are not affected.';

  @override
  String get finterSettingsPrivacyCard => 'Card number';

  @override
  String get finterSettingsPrivacyCardValue =>
      'Masked on the device, never reaches Finter';

  @override
  String get finterSettingsPrivacyCustomer => 'Customer identity';

  @override
  String get finterSettingsPrivacyCustomerValue => 'Pseudonymous ID only (#A7)';

  @override
  String get finterSettingsPrivacyLocation => 'Data location';

  @override
  String get finterSettingsPrivacyRetention => 'Retention period';

  @override
  String get finterLoginTitle => 'Sign in to Finter Tail';

  @override
  String get finterLoginBody => 'Use your email or Google. No wallet needed.';

  @override
  String get finterCreateTitle => 'Create your Finter Tail account';

  @override
  String get finterCreateBody => 'One account for your business.';

  @override
  String get finterAdvanced => 'Advanced';

  @override
  String get finterWalletSignIn => 'Sign in with a wallet';

  @override
  String get finterSetNameTitle => 'What should we call you?';

  @override
  String get finterSetNameBody =>
      'Your name shows next to what you do in Finter Tail, such as approving a campaign.';

  @override
  String get finterDevicesPairFor => 'Which register is this tablet next to?';

  @override
  String get finterDevicesNoRegisters =>
      'No register has reported yet. Connect Hugin below; each register appears with its first receipt.';

  @override
  String finterDevicesRegisterKind(String serial) {
    return 'Hugin register · $serial';
  }

  @override
  String get finterDevicesBranch => 'Branch';

  @override
  String get finterDevicesNeedsBranch => 'Choose a branch';

  @override
  String finterDevicesAssignBranch(String name) {
    return 'Which branch is $name in?';
  }

  @override
  String finterDevicesTabletKind(String register) {
    return 'Till tablet · $register';
  }

  @override
  String get finterDevicesTabletDefaultName => 'Till tablet';

  @override
  String get finterDevicesRemove => 'Remove';

  @override
  String get finterDevicesRemoved => 'Removed';

  @override
  String get finterDevicesNever => 'Not yet';

  @override
  String get finterDevicesCloudNotConnected => 'Not connected';

  @override
  String get finterDevicesCloudConnect => 'Connect Hugin';

  @override
  String get finterDevicesCloudPending => 'Waiting for the first receipt';

  @override
  String get finterDevicesCloudNeedsReauth => 'Needs a new key';

  @override
  String get finterDevicesCloudRotate => 'New key';

  @override
  String get finterDevicesKeyTitle => 'Type these into the Hugin panel';

  @override
  String get finterDevicesKeyEndpoint => 'Address';

  @override
  String get finterDevicesKeyKey => 'Key (X-ApiKey)';

  @override
  String get finterDevicesKeyOnce =>
      'The key is shown only now. If it is lost, make a new one.';

  @override
  String finterDevicesLastImport(int seen, int created) {
    return 'Last import: $seen receipts, $created new';
  }

  @override
  String finterDevicesImporting(int seen) {
    return 'Importing… $seen receipts so far';
  }

  @override
  String finterDevicesTodayPushes(int count) {
    return 'Today: $count receipts';
  }

  @override
  String finterFamily(String family) {
    String _temp0 = intl.Intl.selectLogic(
      family,
      {
        'win_back': 'Win back',
        'second_visit': 'Second visit',
        'vip_thanks': 'Thank-you',
        'quiet_hour': 'Quiet hour',
        'second_item': 'Second item',
        'slow_product': 'Slow product',
        'bundle': 'Bundle',
        'habit_shift': 'Habit shift',
        'early_leave': 'Early leave',
        'order_cut': 'Order cut',
        'other': 'Campaign',
      },
    );
    return '$_temp0';
  }

  @override
  String finterChannel(String channel) {
    String _temp0 = intl.Intl.selectLogic(
      channel,
      {
        'sms': 'SMS',
        'wa': 'WhatsApp',
        'other': 'At the till',
      },
    );
    return '$_temp0';
  }

  @override
  String get finterTodayImpact => 'EXPECTED';

  @override
  String finterTodayImpactValue(String amount) {
    return '≈ $amount';
  }

  @override
  String get finterTodayApprovedTill =>
      'Approved. The cashier sees it on the till card.';

  @override
  String get finterTodayApprovedRemote =>
      'Approved. The message goes out only if consent and İYS allow it.';

  @override
  String finterTodayCouponCode(String code) {
    return 'Coupon code: $code';
  }

  @override
  String get finterTodayStale =>
      'Someone decided this card first. The list was refreshed.';

  @override
  String get finterTodayDecideFailed =>
      'The decision was not saved. Try again.';

  @override
  String get finterTodayNoDecisions =>
      'No decision is waiting. The agent prepares cards on its morning round.';

  @override
  String get finterTodayWhy => 'Why?';

  @override
  String get finterTodayHideWhy => 'Hide';

  @override
  String get finterTodayFormula => 'CALCULATION';

  @override
  String get finterTodayFromAgent => 'Agent';

  @override
  String get finterTodayFromRule => 'Rule';

  @override
  String get finterTodayNoRunning => 'No campaign is running.';

  @override
  String get finterTodayNoRound =>
      'No round yet. The first one runs tomorrow morning.';

  @override
  String get finterTodayRoundOk =>
      'Round finished; the cards passed the checks.';

  @override
  String get finterTodayRoundFailed =>
      'The model did not answer; the cards came from the rules.';

  @override
  String get finterCampaignsActStop => 'Stop';

  @override
  String get finterCampaignsStopped => 'Stopped';

  @override
  String get finterCampaignsEnded => 'Ended';

  @override
  String get finterCampaignsRedeemed => 'Coupons used';

  @override
  String get finterCampaignsReturn => 'Came back';

  @override
  String finterCampaignsReturnValue(int treated, int control) {
    return '$treated% (control $control%)';
  }

  @override
  String finterCampaignsInsufficient(int treated, int control) {
    return 'Not enough customers yet ($treated vs $control); the result means something from 20 on each side.';
  }

  @override
  String finterCampaignsLift(
      String points, String low, String high, String extra) {
    return '$points points more than the control group (range $low to $high); extra revenue $extra.';
  }

  @override
  String finterCampaignsMessages(int sent, int blocked) {
    return '$sent messages sent, $blocked blocked (no consent, İYS or quota).';
  }

  @override
  String get finterCampaignsWaitingRule =>
      'Waiting for your decision in Today.';

  @override
  String get finterCampaignsStopFailed =>
      'The campaign could not be stopped. Try again.';

  @override
  String get finterTillLedeReal =>
      'What the till tablet shows: one card at a time, customers only by alias. Approve or skip it at the register.';

  @override
  String get finterTillNoCards => 'No card is waiting for the till.';

  @override
  String get finterTillPairHint =>
      'Pair a tablet in Devices; the cards appear on it.';

  @override
  String get finterTillOpenDevices => 'Open devices';

  @override
  String get finterTillApprove => 'Approve';

  @override
  String get finterTillCouponTitle => 'Coupon code';

  @override
  String finterTillCouponHint(String alias) {
    return 'Give it to $alias; it works once.';
  }

  @override
  String get finterTillApplied => 'Approved.';

  @override
  String get finterTillSkipped => 'Skipped. The next card comes in a moment.';

  @override
  String get finterTillNext => 'Next card';

  @override
  String get finterTillTodayTitle => 'If they come today';

  @override
  String get finterTillTodayEmpty => 'No open coupon.';

  @override
  String get finterTillArrived => 'Here today';

  @override
  String get finterTillApply => 'Apply';

  @override
  String get finterTillRedeemTitle => 'Customer shows a code';

  @override
  String get finterTillRedeemField => 'Coupon code (6 characters)';

  @override
  String get finterTillRedeem => 'Redeem';

  @override
  String get finterTillRedeemed =>
      'Coupon used. Give the discount at the register.';

  @override
  String get finterTillCouponUsed => 'This coupon was already used.';

  @override
  String get finterTillCouponInvalid => 'No such coupon.';

  @override
  String get finterTillFailed => 'That did not go through. Try again.';

  @override
  String get finterTillPairTitle => 'Pair this tablet';

  @override
  String get finterTillPairBody =>
      'In Finter Tail, open Devices, pick this register and type the six-digit code here.';

  @override
  String get finterTillPairField => 'Pairing code';

  @override
  String get finterTillPairAction => 'Pair';

  @override
  String get finterTillPairFailed =>
      'The code did not work. Ask for a new one.';

  @override
  String get finterTillUnpair => 'Unpair';

  @override
  String get finterTillUnpaired => 'This tablet was removed. Pair it again.';

  @override
  String get finterSegmentAtRisk => 'At risk';

  @override
  String get finterSegmentOccasional => 'Occasional';

  @override
  String get finterCustomersConsents => 'CONSENT';

  @override
  String finterConsentPurpose(String purpose) {
    String _temp0 = intl.Intl.selectLogic(
      purpose,
      {
        'profiling': 'Profile and offers',
        'marketing_sms': 'SMS messages',
        'marketing_wa': 'WhatsApp messages',
        'other': '$purpose',
      },
    );
    return '$_temp0';
  }

  @override
  String finterConsentState(String state) {
    String _temp0 = intl.Intl.selectLogic(
      state,
      {
        'granted': 'Given',
        'withdrawn': 'Withdrawn',
        'other': 'None',
      },
    );
    return '$_temp0';
  }

  @override
  String get finterCustomersTimeline => 'TIMELINE';

  @override
  String get finterCustomersTimelineEmpty => 'Nothing yet.';

  @override
  String finterActivityKind(String kind) {
    String _temp0 = intl.Intl.selectLogic(
      kind,
      {
        'note': 'Note',
        'campaign': 'Campaign',
        'coupon_used': 'Coupon used',
        'consent': 'Consent',
        'other': '$kind',
      },
    );
    return '$_temp0';
  }

  @override
  String get finterCustomersNoteField =>
      'Add a note (no names or phone numbers)';

  @override
  String get finterCustomersNoteAdd => 'Add note';

  @override
  String get finterCustomersNoteFailed => 'The note was not saved.';

  @override
  String get finterCustomersForget => 'Forget this customer (KVKK)';

  @override
  String finterCustomersForgetConfirm(String alias) {
    return '$alias\'s profile, consents and notes are deleted for good. Receipts stay without a customer. Continue?';
  }

  @override
  String get finterCustomersForgetYes => 'Yes, forget';

  @override
  String get finterCustomersForgetOwnerOnly =>
      'Only the business owner can do this.';

  @override
  String get finterCustomersForgetFailed =>
      'The customer was not forgotten. Try again.';

  @override
  String get finterAgentThinking => 'Looking at the receipts…';

  @override
  String get finterAgentFailed =>
      'I could not answer that. Try again in a moment.';

  @override
  String get finterAgentBudgetReached =>
      'This month\'s agent budget is used up. Raise it in Rules or wait for next month.';

  @override
  String get finterAgentNoModel =>
      'No model is set up for the agent yet; the cards still come from the rules.';

  @override
  String get finterAgentEmptyChat =>
      'Ask about your sales or customers. The agent sees only totals and aliases, never names or card numbers.';

  @override
  String finterAgentUsedTools(String tools) {
    return 'Looked at: $tools';
  }

  @override
  String get finterAgentAskLapsing => 'List the customers who stopped coming';

  @override
  String get finterAgentAskSlow => 'What did I sell little of this week?';

  @override
  String get finterAgentAskSaturday => 'What would you suggest for Saturday?';

  @override
  String get finterAgentRulesSave => 'Save rules';

  @override
  String get finterAgentRulesSaved => 'Saved.';

  @override
  String get finterAgentRulesSaveFailed =>
      'The rules were not saved. Try again.';

  @override
  String get finterAgentRulesOwnerOnly =>
      'Only the business owner can change the rules.';

  @override
  String get finterAgentNotesEmpty =>
      'No campaign has finished yet. Notes appear after the 14-day measurement.';

  @override
  String get finterAgentNoteWorked => 'Worked';

  @override
  String get finterAgentNoteInsufficient => 'Too few';

  @override
  String get finterAgentNoteUnclear => 'Unclear';

  @override
  String get finterSalesHeatmapTitle => 'Day × hour';

  @override
  String finterSalesHeatmapWeeks(int weeks) {
    return 'LAST $weeks WEEKS';
  }

  @override
  String get finterSalesHeatmapAria =>
      'Receipts per weekday and hour; darker is busier.';

  @override
  String get finterSalesZTitle => 'End of day (Z)';

  @override
  String get finterSalesZHint => 'OVER 0.5% = MISSING RECEIPTS';

  @override
  String get finterSalesZEmpty => 'No Z report has arrived yet.';

  @override
  String get finterSalesZDate => 'Day';

  @override
  String get finterSalesZNo => 'Z no.';

  @override
  String get finterSalesZTotal => 'Z total';

  @override
  String get finterSalesZReceived => 'Finter got';

  @override
  String get finterSalesZDrift => 'Gap';

  @override
  String finterSalesZDriftValue(String value) {
    return '$value%';
  }

  @override
  String get finterShellNoTillName => 'Till';

  @override
  String get finterSettingsTabStaff => 'Shifts & waste';

  @override
  String get finterSettingsSaved => 'Saved.';

  @override
  String get finterSettingsSaveFailed => 'Not saved. Try again.';

  @override
  String get finterSettingsBranchName => 'Branch name';

  @override
  String get finterSettingsInviteRole => 'Role';

  @override
  String get finterSettingsInviteCode =>
      'Send this code to the person; they type it under \"I have an invitation code\" after signing in. It works once.';

  @override
  String get finterSettingsPrivacyLocationValue =>
      'Decided before the pilot (legal package)';

  @override
  String get finterSettingsPrivacyRetentionValue =>
      'Raw pushes 30 days; a deleted business is erased 30 days later';

  @override
  String get finterSettingsConsentLinkTitle => 'Table card link';

  @override
  String get finterSettingsConsentLinkBody =>
      'Print it as a QR on the table card: customers give consent there with their receipt (last 4 digits and amount).';

  @override
  String get finterSettingsExportTitle => 'Export data';

  @override
  String get finterSettingsExportBody =>
      'A ZIP of CSV files: branches, products, receipts, customers by alias, campaigns, coupons, consents. No phone numbers, card digits or coupon codes.';

  @override
  String get finterSettingsExport => 'Download ZIP';

  @override
  String get finterSettingsExportFailed => 'The export failed. Try again.';

  @override
  String get finterSettingsStaffBody =>
      'Shifts let the agent suggest an early leave in quiet hours; waste lets it suggest baking less.';

  @override
  String get finterSettingsShiftTitle => 'Today\'s shift';

  @override
  String get finterSettingsShiftStart => 'Starts (HH:mm)';

  @override
  String get finterSettingsShiftEnd => 'Ends (HH:mm)';

  @override
  String get finterSettingsShiftStaff => 'People';

  @override
  String get finterSettingsShiftAdd => 'Add shift';

  @override
  String get finterSettingsWasteTitle => 'Today\'s waste';

  @override
  String get finterSettingsWasteProduct => 'Product';

  @override
  String get finterSettingsWasteQty => 'Pieces';

  @override
  String get finterSettingsWasteCost => 'Cost (₺)';

  @override
  String get finterSettingsWasteAdd => 'Add waste';

  @override
  String get finterSettingsStaffInvalid =>
      'Check the values (times as HH:mm, numbers only).';

  @override
  String get finterInviteJoinTitle => 'I have an invitation code';

  @override
  String get finterInviteJoinField => 'Invitation code';

  @override
  String get finterInviteJoin => 'Join';

  @override
  String get finterInviteJoinFailed =>
      'The code did not work. Ask for a new one.';

  @override
  String finterBusinessesBranchCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count branches',
      one: '1 branch',
    );
    return '$_temp0';
  }

  @override
  String finterBusinessesRegisters(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count registers',
      one: '1 register',
      zero: 'No register yet',
    );
    return '$_temp0';
  }

  @override
  String get finterBusinessesRegistersOn => 'Registers connected';

  @override
  String get finterBusinessesRegistersWaiting => 'Waiting for setup';

  @override
  String finterConsentIntro(String business) {
    return '$business would like to remember your visits by your card and send you offers. You choose each one; you can take it back any time on this page.';
  }

  @override
  String get finterConsentProfiling =>
      'Remember my visits and suggest offers at the till';

  @override
  String get finterConsentSms => 'Send me offers by SMS (at most 2 a month)';

  @override
  String get finterConsentPhone => 'Mobile phone';

  @override
  String get finterConsentLast4 => 'Last 4 digits of the card you paid with';

  @override
  String get finterConsentAmount => 'Amount on the receipt (₺)';

  @override
  String get finterConsentSend => 'Send me a code';

  @override
  String get finterConsentCheckForm =>
      'Pick at least one option and fill in the card ending and the amount.';

  @override
  String get finterConsentNoMatch =>
      'We could not find that receipt in the last few hours. Check the card ending and the amount.';

  @override
  String get finterConsentCodeSent => 'We sent a six-digit code to your phone.';

  @override
  String get finterConsentCodeField => 'Code';

  @override
  String get finterConsentConfirm => 'Confirm';

  @override
  String get finterConsentWrongCode => 'The code is wrong or expired.';

  @override
  String get finterConsentDone =>
      'Thank you, saved. You can take it back any time on this page.';

  @override
  String get finterConsentWithdrawLink => 'Take back my consent';

  @override
  String get finterConsentWithdrawIntro =>
      'Type the phone you gave; we send a code to confirm.';

  @override
  String get finterConsentWithdrawn =>
      'Done. You will get no more offers from this business.';

  @override
  String get finterConsentFailed => 'That did not go through. Try again.';

  @override
  String get finterConsentTooMany =>
      'Too many tries. Wait a little and try again.';

  @override
  String get finterConsentLinkInvalid =>
      'This link does not work. Scan the QR on the table card again.';

  @override
  String finterConsentTextVersion(String version) {
    return 'Consent text version $version';
  }

  @override
  String get widgetGalleryTitle => 'Widget gallery';

  @override
  String get widgetGalleryDescription =>
      'Compare layouts, section tabs and page states.';

  @override
  String get widgetGalleryList => 'List and discovery';

  @override
  String get widgetGalleryDetail => 'Details';

  @override
  String get widgetGalleryChat => 'Chat';

  @override
  String get widgetGalleryForm => 'Form and settings';

  @override
  String get widgetGalleryTool => 'Full-screen tool';

  @override
  String get widgetGalleryTheme => 'Theme';

  @override
  String get widgetGalleryBone => 'Bone';

  @override
  String get widgetGalleryWidth => 'Preview width';

  @override
  String get widgetGalleryText => 'Text size';

  @override
  String get widgetGalleryState => 'Page state';

  @override
  String get widgetGalleryReady => 'Content';

  @override
  String get widgetGalleryLoading => 'Loading';

  @override
  String get widgetGalleryEmpty => 'No results';

  @override
  String get widgetGalleryError => 'Could not load the page';

  @override
  String get widgetGalleryOffline => 'You are offline';

  @override
  String get widgetGallerySignIn => 'Sign in to continue';

  @override
  String get widgetGalleryForbidden => 'You do not have access';

  @override
  String get widgetGalleryName => 'Name';

  @override
  String get widgetGalleryChatIntro => 'What can I help you with?';

  @override
  String get widgetGalleryMessage => 'Write a message';

  @override
  String get widgetGallerySend => 'Send';

  @override
  String get widgetGalleryAll => 'All agents';

  @override
  String get widgetGallerySaved => 'Saved';

  @override
  String get widgetGallerySearch => 'Search agents';

  @override
  String get widgetGalleryResults => 'Agents';

  @override
  String get widgetGallerySegmentExample => 'Settings selector';

  @override
  String get widgetGalleryFit => 'Fit screen';

  @override
  String get finterSetupProgress => 'Setup progress';

  @override
  String get finterSetupFirstCampaign => 'Approve the first campaign';

  @override
  String get finterSetupFinished => 'Setup complete';

  @override
  String get settingsRolesTab => 'Roles';

  @override
  String get settingsRolesBlurb =>
      'Admins manage the platform settings on this page; operators approve Embassy links and jobs. Wallets in ADMIN_WALLETS are always admins and are changed on the server.';

  @override
  String get settingsRolesEmpty => 'No roles granted yet.';

  @override
  String get settingsRolesFromEnv => 'ADMIN_WALLETS';

  @override
  String settingsRolesGrantedBy(String wallet) {
    return 'granted by $wallet';
  }

  @override
  String get settingsRolesWallet => 'Wallet address';

  @override
  String get settingsRolesRole => 'Role';

  @override
  String get settingsRolesAdmin => 'Admin';

  @override
  String get settingsRolesOperator => 'Operator';

  @override
  String get settingsRolesGrant => 'Grant role';

  @override
  String get settingsRolesGranted => 'Role granted';

  @override
  String get settingsRolesRevokeTitle => 'Remove this role?';

  @override
  String settingsRolesRevokeBody(String wallet, String role) {
    return '$wallet loses the $role role. Other servers apply it within 30 seconds.';
  }

  @override
  String get settingsRolesRevokeConfirm => 'Remove role';

  @override
  String get settingsRolesRevoked => 'Role removed';

  @override
  String settingsRolesFailed(String error) {
    return 'Could not change the role: $error';
  }

  @override
  String get legendHelpKeyboard => 'Keyboard';

  @override
  String get legendHelpKeyboardDesc =>
      'Tab moves between nodes, arrows move the selection (Shift: further), Enter opens the inspector, C then Tab and Enter connects two nodes';

  @override
  String legendKbNodeSelected(String title, int index, int count) {
    return '$title, node $index of $count';
  }

  @override
  String legendKbConnectStart(String title) {
    return 'Connecting from $title. Tab to a target, Enter to connect, Escape to cancel.';
  }

  @override
  String legendKbConnectTarget(String title) {
    return 'Target $title. Enter to connect.';
  }

  @override
  String get legendKbConnectCancelled => 'Connection cancelled';

  @override
  String legendKbNoInput(String title) {
    return '$title has no input';
  }

  @override
  String legendKbInspectorOpen(String title) {
    return 'Editing $title in the inspector';
  }

  @override
  String get embassyNodeAppTitle => 'Embassy node';

  @override
  String get embassyConnectTitle => 'Connect to an Embassy node';

  @override
  String get embassyConnectDescription =>
      'Enter the HTTPS address provided by your organization. You’ll sign in with a wallet on that node.';

  @override
  String get embassyConnectHint => 'https://node.example.org:8443';

  @override
  String get embassyConnectAction => 'Continue';

  @override
  String get embassyChangeNode => 'Change node';

  @override
  String get embassyInvalidAddress =>
      'Enter an HTTPS address with a host and optional port, without a path or credentials.';

  @override
  String get embassyInvalidConfig =>
      'Check EMBASSY_NODE_URL in the web build. Use an HTTPS address with a host and optional port.';

  @override
  String get embassyNodeLoginEyebrow => 'Embassy node';

  @override
  String get embassyNodeLoginTitle => 'Sign in to this node';

  @override
  String get embassyNodeLoginLede =>
      'Sign a one-time message with a wallet that has a role on this node. The signature only proves the wallet is yours; nothing is sent on-chain.';

  @override
  String get embassyNodeLoginCta => 'Connect wallet and sign';

  @override
  String get embassyNodeAddressLabel => 'Node API';

  @override
  String get embassyNodeNetworkWrong =>
      'Your wallet is on another network. Signatures on this node are made for Monad testnet.';

  @override
  String get embassyNodeNetworkSwitch => 'Switch to Monad testnet';

  @override
  String get embassyProfileTitle => 'Profile';

  @override
  String get embassyProfileWallet => 'Wallet';

  @override
  String get embassyProfileNode => 'Connected node';

  @override
  String get embassyProfileSession => 'Session ends';

  @override
  String get embassyProfileSessionHint =>
      'Renews by itself while the panel is open.';

  @override
  String get embassyProfileRoles => 'Roles';

  @override
  String get embassyProfileRoleOwner =>
      'Signs Officer changes and freezes the node in an emergency.';

  @override
  String get embassyProfileRoleOperator =>
      'Manages tools, policies, jobs and node settings, and proposes Officer changes.';

  @override
  String get embassyProfileRoleOfficer =>
      'Signs agreements, approves reports and incoming jobs.';

  @override
  String get embassyProfileRoleAuditor =>
      'Reads agreements, runs and the audit log.';

  @override
  String get embassySendJobTitle => 'Send remote job';

  @override
  String get embassySendJobHint =>
      'The data travels encrypted. Only its hash goes on chain.';

  @override
  String get embassyRemoteJobTitle => 'Remote job';

  @override
  String get embassyRemoteJobProgress => 'Progress';

  @override
  String get embassyRemoteJobWaiting =>
      'No result yet. This page updates by itself.';

  @override
  String get embassyRemoteJobNoResult => 'This job ended without a result.';

  @override
  String get embassyDryRunning =>
      'The dry run is in progress. It can take a few minutes.';

  @override
  String get embassyNodeSignOut => 'Sign out';

  @override
  String get embassyNodeRoleOwner => 'Owner';

  @override
  String get embassyNodeRoleOperator => 'Operator';

  @override
  String get embassyNodeRoleOfficer => 'Officer';

  @override
  String get embassyNodeRoleAuditor => 'Auditor';

  @override
  String get embassyNodeLive => 'Live';

  @override
  String get embassyNodeLivePaused => 'Live updates paused';

  @override
  String get embassyToolClass => 'Data class';

  @override
  String get embassyToolSearch =>
      'Search by name, description, service or endpoint';

  @override
  String get embassyToolEnabled => 'Enabled';

  @override
  String get embassyToolDisabled => 'Disabled';

  @override
  String embassyToolResults(Object shown, Object total) {
    return '$shown / $total tools';
  }

  @override
  String get embassyToolAdd => 'Add tools';

  @override
  String get embassyJobsLegacy =>
      'This node does not provide a pending total. Check the next page for more jobs.';

  @override
  String get embassyAuditMemory =>
      'Verification and signed export require a persistent audit log.';

  @override
  String get embassyAuditRange => 'The end must be on or after the start.';

  @override
  String get embassyAuditLogChained => 'Hash chain enabled';

  @override
  String get embassyAuditLogMemory => 'In-memory log · No hash chain';

  @override
  String get embassyAuditPickDate => 'Choose date';

  @override
  String get embassyAuditPending => 'Changes are not applied yet.';

  @override
  String get embassyNodeAccount => 'Node account';

  @override
  String get embassyLeave => 'Discard changes and leave?';

  @override
  String get embassyStay => 'Keep editing';

  @override
  String get embassyDiscard => 'Discard and leave';

  @override
  String embassyCopyValue(Object label) {
    return 'Copy $label';
  }

  @override
  String get embassyCopied => 'Copied';

  @override
  String get embassyCopyError =>
      'Could not copy. Select the text to copy it manually.';

  @override
  String get embassyLinkNone => 'No active link';

  @override
  String get embassyJobResults => 'Job output';

  @override
  String get embassyNodeFilteredEmpty => 'No matches for this filter.';

  @override
  String get embassyChainUnavailable =>
      'Could not read the on-chain audit head.';

  @override
  String get embassyNodeHealth => 'Component status';

  @override
  String get embassyHealthDb => 'Database';

  @override
  String get embassyHealthRpc => 'RPC';

  @override
  String get embassyHealthLlm => 'Language model';

  @override
  String get embassyHealthPeers => 'Peers';

  @override
  String get embassyHealthWorker => 'Chain worker';

  @override
  String get embassyHealthLag => 'Listener lag';

  @override
  String get embassyHealthOk => 'Healthy';

  @override
  String get embassyHealthDegraded => 'Degraded';

  @override
  String get embassyHealthDown => 'Down';

  @override
  String get embassyHealthDisabled => 'Disabled';

  @override
  String get embassyHealthUnknown => 'Unknown';

  @override
  String get embassyDashUninitialized => 'Not set up';

  @override
  String get embassyDashLocked => 'Locked';

  @override
  String get embassyDashKeysReady => 'Keys ready';

  @override
  String get embassyDashRegistering => 'Registering';

  @override
  String get embassyAuditFilters => 'Filters';

  @override
  String get embassyAuditDateHint => 'YYYY-MM-DD';

  @override
  String get embassyAuditLogin => 'Signed in';

  @override
  String get embassyAuditLoginFailed => 'Sign-in failed';

  @override
  String get embassyAuditLoginDenied => 'Sign-in denied';

  @override
  String get embassyAuditAccessDenied => 'Access denied';

  @override
  String get embassyAuditViewed => 'Audit log viewed';

  @override
  String get embassyAuditCreated => 'Export created';

  @override
  String get embassyAuditApproved => 'Report approved';

  @override
  String get embassyAuditRejected => 'Report rejected';

  @override
  String get embassyAuditVerified => 'Integrity verified';

  @override
  String get embassyAuditFailed => 'Integrity check failed';

  @override
  String get embassyAuditHealthAlert => 'Health alert';

  @override
  String get embassyAuditHealthResolved => 'Component recovered';

  @override
  String get embassyEventAgentBound => 'Agent bound';

  @override
  String get embassyEventAgentUnbound => 'Assignment removed';

  @override
  String get embassyEventAgreementCancelRequested =>
      'Agreement cancellation requested';

  @override
  String get embassyEventAgreementLoreSet => 'Agreement Lore setting changed';

  @override
  String get embassyEventAgreementReceived => 'Agreement proposal received';

  @override
  String get embassyEventAgreementWithdrawn => 'Agreement proposal withdrawn';

  @override
  String get embassyEventAssistantPreview => 'Assistant preview created';

  @override
  String get embassyEventBackupCreated => 'Backup created';

  @override
  String get embassyEventBlobExpired => 'Stored file expired';

  @override
  String get embassyEventDungeonMasterTurn => 'Dungeon Master replied';

  @override
  String get embassyEventJobCancelRequested =>
      'Remote job cancellation requested';

  @override
  String get embassyEventJobStatusChanged => 'Remote job status changed';

  @override
  String get embassyEventLinkScopeAttached => 'Scope attached to tool link';

  @override
  String get embassyEventNodeRotationConfirmed => 'Node key rotation confirmed';

  @override
  String get embassyEventNodeRotationSubmitted => 'Node key rotation submitted';

  @override
  String get embassyEventPeerMessageRefused => 'Peer message refused';

  @override
  String get embassyEventPeerPairRequested => 'Pairing requested';

  @override
  String get embassyEventPolicyDeleted => 'Policy rule deleted';

  @override
  String get embassyEventPolicyUpdated => 'Policy rule updated';

  @override
  String get embassyEventReportAnchorFailed => 'Report could not be anchored';

  @override
  String get embassyEventReportAnchorSubmitted =>
      'Report hash sent to the chain';

  @override
  String get embassyEventReportDownloaded => 'Report downloaded';

  @override
  String get embassyEventReportLoreIndexFailed =>
      'Report could not be added to Lore';

  @override
  String get embassyEventReportLoreIndexed => 'Report added to Lore';

  @override
  String get embassyEventReportLoreRemoved => 'Report removed from Lore';

  @override
  String get embassyEventReportPreviewed => 'Report viewed';

  @override
  String get embassyEventReportReceiptConfirmed => 'Report receipt confirmed';

  @override
  String get embassyEventReportReceived => 'Report received';

  @override
  String get embassyEventServiceAuthSet => 'Service credentials saved';

  @override
  String get embassyEventTamperDetected => 'Tampering detected';

  @override
  String get embassyEventTemplateCreated => 'Template created';

  @override
  String get embassyEventTemplateWorkspace => 'Template workspace changed';

  @override
  String get embassyEventToolCalled => 'Tool called';

  @override
  String get embassyEventToolClassified => 'Tool access or data class changed';

  @override
  String get embassyEventToolTested => 'Tool tested';

  @override
  String get embassyEventToolsImported => 'Tools imported';

  @override
  String get embassyEventToolsResyncPending => 'Tool update awaiting approval';

  @override
  String get embassyEventToolsResynced => 'Tools updated';

  @override
  String embassyNodeRequestId(String id) {
    return 'Request $id';
  }

  @override
  String get embassyNodeErrUnreachable => 'The node did not answer.';

  @override
  String get embassyNodeErrUnreachableNext =>
      'Check the node address and that the node is running. If this page is served from another address, add it to EMBASSY_CORS_ORIGINS on the node.';

  @override
  String get embassyNodeErrWalletUnavailable => 'No wallet answered.';

  @override
  String get embassyNodeErrWalletUnavailableNext =>
      'Install or unlock MetaMask, then try again.';

  @override
  String get embassyNodeErrGoogleWallet =>
      'Your Google wallet could not be opened.';

  @override
  String get embassyNodeErrGoogleWalletNext =>
      'Try again in a minute, or sign in with MetaMask.';

  @override
  String get embassyNodeErrGoogleSignature =>
      'Your Google wallet did not sign.';

  @override
  String get embassyNodeErrGoogleSignatureNext =>
      'Nothing was changed. Try again; if it repeats, sign out and continue with Google again.';

  @override
  String get embassyGoogleWalletNoRole =>
      'This is your Google wallet. To use this node, its owner must give this address a role.';

  @override
  String get embassyNodeErrSignCancelled =>
      'The wallet did not return a signature.';

  @override
  String get embassyNodeErrSignCancelledNext =>
      'Nothing was changed. Check the selected account and pending wallet requests, then try again.';

  @override
  String get embassyLocalNetworkRequired =>
      'This signature requires the local Hardhat network.';

  @override
  String get embassyLocalNetworkNext =>
      'Select Hardhat (31337) in your wallet and sign again. To add the network, use http://127.0.0.1:18545 and the ETH symbol.';

  @override
  String get embassyNodeErrMessageMismatch =>
      'The node asked this wallet to sign an unexpected message.';

  @override
  String get embassyNodeErrMessageMismatchNext =>
      'Do not sign it. Check that the address above is your node.';

  @override
  String get embassyNodeErrNoRole => 'This wallet has no role on this node.';

  @override
  String get embassyNodeErrNoRoleNext =>
      'Ask the node owner to add this wallet as an operator, officer or auditor.';

  @override
  String get embassyNodeErrDigestMismatch =>
      'What the node asked to sign does not match the fields shown.';

  @override
  String get embassyNodeErrDigestMismatchNext =>
      'Do not sign. Reload the page; if it happens again, check the node\'s logs.';

  @override
  String get embassyNodeErrUnknown => 'The node refused the request.';

  @override
  String get embassySignTitle => 'Review before signing';

  @override
  String get embassySignLede =>
      'Your wallet will sign exactly these fields. The digest was recomputed on this device.';

  @override
  String get embassySignType => 'Type';

  @override
  String get embassySignContract => 'Contract';

  @override
  String get embassySignChain => 'Chain';

  @override
  String get embassySignDigest => 'Digest';

  @override
  String get embassySignDigestOk => 'Digest matches the node';

  @override
  String get embassySignCta => 'Sign with wallet';

  @override
  String get embassySignCancel => 'Cancel';

  @override
  String get embassyNodeErrBadResponse =>
      'The node answered in a form this dashboard cannot read.';

  @override
  String get embassyNodeErrBadResponseNext =>
      'The dashboard and the node may be different versions. Update one to match the other.';

  @override
  String get embassyNodeNavDashboard => 'Dashboard';

  @override
  String get embassyNodeNavTools => 'Tools';

  @override
  String get embassyNodeNavAgreements => 'Agreements';

  @override
  String get embassyNodeNavRuns => 'Jobs';

  @override
  String get embassyNodeNavAudit => 'Audit';

  @override
  String get embassyNodeNotSetUp =>
      'This node is not set up yet. The owner sets it up before anyone can sign in.';

  @override
  String get embassyNodeOpenSetup => 'Set up this node';

  @override
  String get embassySetupTitle => 'Set up this node';

  @override
  String get embassySetupLede =>
      'Four steps: lock the key vault with a passphrase, create the node keys, sign the registration with the owner wallet, and wait for it on Monad testnet.';

  @override
  String get embassySetupStepVault => 'Passphrase';

  @override
  String get embassySetupStepKeys => 'Keys';

  @override
  String get embassySetupStepOwner => 'Owner signature';

  @override
  String get embassySetupStepRegister => 'Registration';

  @override
  String embassySetupVaultLede(int min) {
    return 'The passphrase encrypts the node\'s keys on disk. It is needed after every restart and cannot be recovered. At least $min characters.';
  }

  @override
  String get embassySetupPassphrase => 'Passphrase';

  @override
  String get embassySetupPassphraseAgain => 'Passphrase again';

  @override
  String embassySetupPassTooShort(int min) {
    return 'Use at least $min characters.';
  }

  @override
  String get embassySetupPassMismatch => 'The two passphrases differ.';

  @override
  String get embassySetupVaultCta => 'Create vault';

  @override
  String get embassySetupUnlockTitle => 'Unlock the vault';

  @override
  String get embassySetupUnlockLede =>
      'The node restarted and its keys are locked. Enter the vault passphrase to continue.';

  @override
  String get embassySetupUnlockCta => 'Unlock';

  @override
  String get embassySetupKeysLede =>
      'Creates the node\'s operator wallet and its encryption keys inside the vault. The private keys never leave the node.';

  @override
  String get embassySetupKeysCta => 'Create keys';

  @override
  String get embassySetupOwnerLede =>
      'The owner wallet approves this node on the Registry. It must be a different wallet from the node\'s operator wallet; it only signs, it pays no gas.';

  @override
  String get embassySetupOperator => 'Operator wallet';

  @override
  String get embassySetupOwner => 'Owner wallet';

  @override
  String get embassySetupOwnerConnect => 'Connect owner wallet';

  @override
  String get embassySetupOwnerIsOperator =>
      'This is the node\'s own operator wallet. Connect the owner\'s wallet instead.';

  @override
  String get embassySetupDisplayName => 'Display name';

  @override
  String get embassySetupBlobEndpoint => 'Blob endpoint';

  @override
  String get embassySetupBlobHelper =>
      'Public address where peers fetch encrypted payloads from this node (port 8098).';

  @override
  String get embassySetupRegisterCta => 'Review and sign registration';

  @override
  String get embassySetupRegisteringLede =>
      'The registration is on its way to the Registry. This page updates when the transaction is final.';

  @override
  String get embassySetupDoneTitle => 'Registered';

  @override
  String get embassySetupDoneLede =>
      'The node is on the Registry. Sign in with the owner or an operator wallet.';

  @override
  String get embassySetupGoSignIn => 'Go to sign-in';

  @override
  String get embassySetupKeyVersion => 'Key version';

  @override
  String get embassySetupTx => 'Transaction';

  @override
  String get embassyDashLede =>
      'Node status, registration details and recent activity.';

  @override
  String get embassyDashNotRegistered =>
      'This node is not registered yet; peers cannot reach it.';

  @override
  String get embassyDashIdentity => 'Identity';

  @override
  String get embassyDashNodeIdentity => 'Node identity';

  @override
  String get embassyDashState => 'Setup state';

  @override
  String get embassyDashActivity => 'Recent activity';

  @override
  String get embassyDashAllActivity => 'All activity';

  @override
  String get embassyDashNoActivity => 'Nothing recorded yet.';

  @override
  String get embassyAuditType => 'Event';

  @override
  String get embassyAuditActor => 'Actor';

  @override
  String get embassyAuditApply => 'Apply';

  @override
  String get embassyAuditMore => 'Load more';

  @override
  String get embassyToolsLede =>
      'Services agents may use on this node. A tool you have not allowed cannot be called.';

  @override
  String get embassyToolImport => 'Import a service';

  @override
  String get embassyToolSpecUrl => 'Spec URL';

  @override
  String get embassyToolSpecPaste => 'Or paste the spec (JSON or YAML)';

  @override
  String get embassyToolBaseUri => 'Base URI';

  @override
  String get embassyToolBaseHelper =>
      'Where the service answers. Leave empty to resync a service that is already imported.';

  @override
  String get embassyToolPreview => 'Preview import';

  @override
  String get embassyToolService => 'Service';

  @override
  String embassyToolSkipped(int count, String list) {
    return '$count parts of the spec were not imported:\n$list';
  }

  @override
  String get embassyToolConfidentialNote =>
      'Confidential tools are never offered to agents; they can still be tested here.';

  @override
  String embassyToolConfirm(int count) {
    return 'Import $count tools';
  }

  @override
  String embassyToolImported(int count) {
    return '$count tools imported.';
  }

  @override
  String get embassyToolResyncQueued =>
      'The service already exists; the differences wait for approval below.';

  @override
  String get embassyToolDiscover => 'Find services';

  @override
  String get embassyToolCidrs => 'Address ranges';

  @override
  String get embassyToolCidrsHelper =>
      'Comma-separated CIDRs within the node\'s allowed ranges. Leave empty to look at local Docker containers.';

  @override
  String get embassyToolDiscoverCta => 'Search';

  @override
  String get embassyToolNoCandidates =>
      'No services with an OpenAPI spec were found.';

  @override
  String get embassyToolUseCandidate => 'Use';

  @override
  String get embassyToolPending => 'Waiting for approval';

  @override
  String embassyToolPendingCounts(int added, int changed, int removed) {
    return '$added added · $changed changed · $removed removed';
  }

  @override
  String get embassyToolApprove => 'Approve';

  @override
  String get embassyToolCatalog => 'Catalogue';

  @override
  String get embassyToolEmpty =>
      'No tools yet. Add them with “Import a service”.';

  @override
  String get embassyToolClassPublic => 'Public';

  @override
  String get embassyToolClassInternal => 'Internal';

  @override
  String get embassyToolClassConfidential => 'Confidential';

  @override
  String get embassyToolAgentAccess => 'Agents may call';

  @override
  String get embassyToolTest => 'Test';

  @override
  String get embassyToolTestTitle => 'Test the tool';

  @override
  String get embassyToolTestLede =>
      'The service is called once. Personal data in the answer is masked.';

  @override
  String get embassyToolArgs => 'Parameters (JSON object)';

  @override
  String get embassyToolArgsInvalid =>
      'Enter a valid JSON object. It can be empty.';

  @override
  String get embassyToolConfirmConfidential =>
      'I understand this tool returns confidential data.';

  @override
  String get embassyToolRun => 'Run test';

  @override
  String get embassyToolRunAgain => 'Run again';

  @override
  String get embassyToolAsJson => 'Edit as JSON';

  @override
  String get embassyToolAsForm => 'Back to the form';

  @override
  String get embassyToolAllOptional =>
      'Every field is optional. Empty ones are not sent.';

  @override
  String get embassyToolEmptyOmitted => 'Fields you leave empty are not sent.';

  @override
  String get embassyToolNoParams => 'This tool takes no parameters.';

  @override
  String embassyToolRequiredLabel(String name) {
    return '$name (required)';
  }

  @override
  String get embassyToolArgRequired => 'This parameter is required.';

  @override
  String get embassyToolArgType => 'The value has the wrong type.';

  @override
  String get embassyToolArgValue => 'The tool does not accept this value.';

  @override
  String embassyToolArgsUnknown(String names) {
    return 'This tool has no such parameter: $names. The service was not called.';
  }

  @override
  String embassyToolArgsKnown(String names) {
    return 'Parameters you can use: $names';
  }

  @override
  String get embassyToolArgsRejected =>
      'Parameters not accepted, the service was not called';

  @override
  String get embassyToolBoolUnset => 'Do not send';

  @override
  String get embassyToolBoolTrue => 'Yes (true)';

  @override
  String get embassyToolBoolFalse => 'No (false)';

  @override
  String get embassyToolConfidentialPrivate =>
      'Only you see the answer. The node does not store it.';

  @override
  String get embassyToolTimeout => 'The service did not answer in time';

  @override
  String get embassyToolUnreachable => 'The service could not be called';

  @override
  String get embassyToolUnreachableHelp =>
      'Check that the service is running and that this node can reach its address, then run the test again.';

  @override
  String embassyToolHttp(int status) {
    return 'HTTP $status';
  }

  @override
  String embassyToolSizeBytes(int count) {
    return '$count bytes';
  }

  @override
  String embassyToolSizeKb(double size) {
    final intl.NumberFormat sizeNumberFormat =
        intl.NumberFormat.decimalPatternDigits(
            locale: localeName, decimalDigits: 1);
    final String sizeString = sizeNumberFormat.format(size);

    return '$sizeString KB';
  }

  @override
  String embassyToolMaskedCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count values masked',
      one: '1 value masked',
    );
    return '$_temp0';
  }

  @override
  String get embassyToolViewTable => 'Table';

  @override
  String get embassyToolViewRaw => 'Raw answer';

  @override
  String get embassyToolCopy => 'Copy answer';

  @override
  String get embassyToolNoRecords => 'No records for these parameters.';

  @override
  String get embassyToolCutRaw =>
      'The answer was cut at the 2 KB preview limit.';

  @override
  String embassyToolCutRows(int shown) {
    return 'Only the first $shown records arrived, because the preview holds at most 2 KB. Narrow the parameters to see the ones you need.';
  }

  @override
  String embassyToolCutRowsOf(int total, int shown) {
    return 'The first $shown of $total records arrived, because the preview holds at most 2 KB. Narrow the parameters to see the ones you need.';
  }

  @override
  String get embassyToolResultOk => 'Succeeded';

  @override
  String get embassyToolResultFail => 'Failed';

  @override
  String embassyToolMs(int ms) {
    return '$ms ms';
  }

  @override
  String get embassyAgrTabAgreements => 'Agreements';

  @override
  String get embassyAgrTabPartners => 'Partners';

  @override
  String get embassyAgrTabTemplates => 'Templates';

  @override
  String get embassyAgrPropose => 'Propose an agreement';

  @override
  String get embassyAgrFilterStatus => 'Status';

  @override
  String get embassyAgrFilterAll => 'All';

  @override
  String get embassyAgrStatusProposed => 'Proposed';

  @override
  String get embassyAgrStatusActive => 'Active';

  @override
  String get embassyAgrStatusRejected => 'Rejected';

  @override
  String get embassyAgrStatusCancelled => 'Cancelled';

  @override
  String get embassyAgrStatusExpired => 'Expired';

  @override
  String get embassyAgrEmpty => 'No agreements yet.';

  @override
  String get embassyAgrFilteredEmpty => 'No agreements in this state';

  @override
  String get embassyAgrShowAll => 'Show all';

  @override
  String get embassyAgrNoneSelected => 'No agreement selected';

  @override
  String get embassyAgrRoleRequester => 'We receive reports';

  @override
  String get embassyAgrRoleProvider => 'We provide reports';

  @override
  String embassyAgrRuns(int used, int max) {
    return '$used of $max runs';
  }

  @override
  String embassyAgrUntil(String date) {
    return 'until $date';
  }

  @override
  String get embassyAgrSuspended => 'Suspended';

  @override
  String get embassyAgrDetailTitle => 'Agreement';

  @override
  String get embassyAgrCounterparty => 'Other party';

  @override
  String get embassyAgrTemplate => 'Report template';

  @override
  String get embassyAgrTermsHash => 'Terms hash';

  @override
  String get embassyAgrTermsVerified =>
      'The terms match their hash (checked on this device).';

  @override
  String get embassyAgrTermsNotVerified =>
      'The terms do not match their hash. Do not sign anything for this agreement.';

  @override
  String get embassyAgrSchedule => 'Schedule';

  @override
  String get embassyAgrRunsLabel => 'Runs';

  @override
  String get embassyAgrConditions => 'Conditions';

  @override
  String get embassyAgrChain => 'On chain';

  @override
  String get embassyAgrTx => 'Transaction';

  @override
  String get embassyAgrFeasibility => 'What this node cannot do yet';

  @override
  String get embassyAgrFeasibilityOk =>
      'This node can do everything the terms ask.';

  @override
  String embassyAgrMismatch(String reason) {
    return 'These terms differ from the proposal on chain: $reason';
  }

  @override
  String embassyAgrChangeRequested(String note) {
    return 'The provider asked for changes: $note';
  }

  @override
  String embassyAgrCancelPending(String who, String date) {
    return 'Cancellation requested by $who. Unless the other side also asks, the request lapses on $date.';
  }

  @override
  String get embassyAgrDecide => 'Decision';

  @override
  String get embassyAgrAccept => 'Accept';

  @override
  String get embassyAgrReject => 'Reject';

  @override
  String get embassyAgrChange => 'Ask for changes';

  @override
  String get embassyAgrWithdraw => 'Withdraw';

  @override
  String get embassyAgrRequestCancel => 'Request cancellation';

  @override
  String get embassyAgrReason => 'Reason (optional)';

  @override
  String get embassyAgrChangeNote => 'Reason, or what you would accept';

  @override
  String get embassyAgrDecisionSent => 'Decision recorded.';

  @override
  String get embassyAgrSignDecision => 'Decision';

  @override
  String get embassyAgrSignAgreement => 'Agreement';

  @override
  String get embassyAgrSignProvider => 'Provider';

  @override
  String get embassyAgrSignMaxRuns => 'Maximum runs';

  @override
  String get embassyAgrSignValidUntil => 'Valid until';

  @override
  String get embassyCheckTermsHash =>
      'The terms hash is the hash of these terms';

  @override
  String get embassyCheckSignedTerms => 'The message to sign names these terms';

  @override
  String get embassyCheckTemplate => 'The message to sign names this template';

  @override
  String get embassyCheckProvider => 'The message to sign names this provider';

  @override
  String get embassyCheckMaxRuns => 'The message to sign has this run limit';

  @override
  String get embassyCheckValidUntil => 'The message to sign has this end date';

  @override
  String get embassyCheckDigest => 'The digest matches the node\'s';

  @override
  String get embassyCondNoPii => 'No personal data';

  @override
  String get embassyCondLocalLlm => 'Local model only';

  @override
  String get embassyCondCloud => 'Cloud model allowed';

  @override
  String get embassyCondHuman => 'An Officer approves each report';

  @override
  String get embassyCondMaxBytes => 'Largest report (bytes)';

  @override
  String get embassyCondForbidden =>
      'Fields that may not appear (comma separated)';

  @override
  String get embassyCondMinGroup => 'Smallest group size';

  @override
  String get embassyCondTools =>
      'Provider tools the report needs (comma separated)';

  @override
  String get embassyYes => 'Yes';

  @override
  String get embassyNo => 'No';

  @override
  String get embassyPeerWallet => 'Node address';

  @override
  String get embassyPeerEndpoint => 'Peer endpoint (https://…)';

  @override
  String get embassyPeerPairThis => 'Pair';

  @override
  String get embassyPeerConfirm => 'Accept';

  @override
  String get embassyPeerDecline => 'Decline';

  @override
  String get embassyPeerRevoke => 'Revoke';

  @override
  String get embassyPeerAdd => 'Add partner';

  @override
  String get embassyPeerWalletInvalid =>
      'Enter a node address: 0x and 40 characters.';

  @override
  String get embassyPeerNoAgreements => 'No agreements';

  @override
  String embassyPeerRevokeTitle(String name) {
    return 'Revoke $name?';
  }

  @override
  String embassyPeerRevokeSuspends(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count open agreements will be suspended.',
      one: '1 open agreement will be suspended.',
      zero: 'There is no open agreement with this partner.',
    );
    return '$_temp0';
  }

  @override
  String get embassyPeerRevokeSuspendsUnknown =>
      'Every open agreement with this partner will be suspended.';

  @override
  String get embassyPeerRevokeFinal =>
      'No reports can run on a suspended agreement, and pairing again does not reopen it.';

  @override
  String embassyAgrWithPartner(String name) {
    return 'Agreements with $name';
  }

  @override
  String get embassyAgrAllPartners => 'Show all agreements';

  @override
  String get embassyTechIds => 'Identifiers';

  @override
  String get embassyTechHashes => 'Hashes';

  @override
  String get embassyTechHashesMatch => 'The hashes match';

  @override
  String get embassyTechHashesDiffer => 'The hashes do not match';

  @override
  String get embassyTechTransactions => 'Chain transactions';

  @override
  String get embassyPeerEmpty => 'No partner nodes yet.';

  @override
  String get embassyPeerAwaiting => 'waiting for you';

  @override
  String get embassyPeerDirectory => 'Registry directory';

  @override
  String embassyPeerDirectoryStale(int seconds) {
    return 'The directory is $seconds s behind the chain. New pairings wait until it catches up.';
  }

  @override
  String get embassyPeerSelf => 'this node';

  @override
  String get embassyPeerCompromised => 'key compromised';

  @override
  String get embassyPeerFrozen => 'frozen';

  @override
  String get embassyPeerTrustPending => 'Pending';

  @override
  String get embassyPeerTrustTrusted => 'Trusted';

  @override
  String get embassyPeerTrustRevoked => 'Revoked';

  @override
  String get embassyPeerTrustRejected => 'Declined';

  @override
  String get embassyProposeStepTemplate => 'Provider';

  @override
  String get embassyProposeStepTerms => 'Terms';

  @override
  String get embassyProposeStepReview => 'Review';

  @override
  String get embassyProposeStepSign => 'Sign';

  @override
  String get embassyProposeProvider => 'Provider node';

  @override
  String get embassyProposeNoPeers =>
      'Pair with a node before proposing an agreement.';

  @override
  String get embassyProposeTemplate => 'Report template';

  @override
  String get embassyProposeNoTemplates => 'Create a report template first.';

  @override
  String get embassyProposeHashUnverified =>
      'This template\'s hash does not match its definition. Pick another version.';

  @override
  String get embassyProposeValidDays => 'Valid for (days)';

  @override
  String get embassyProposeMaxRuns => 'Maximum runs';

  @override
  String get embassyProposeSchedule => 'Schedule (cron, optional)';

  @override
  String get embassyProposeNext => 'Next';

  @override
  String get embassyProposeBack => 'Back';

  @override
  String get embassyProposeBuild => 'Prepare the proposal';

  @override
  String get embassyProposeSign => 'Sign and propose';

  @override
  String get embassyProposeChecksFailed =>
      'A check failed, so signing is off. Go back and prepare the proposal again.';

  @override
  String get embassyProposeInvalid =>
      'Choose a provider and a template, and enter a positive number of days and runs.';

  @override
  String get embassyTplNew => 'New template';

  @override
  String get embassyTplEmpty => 'No report templates yet.';

  @override
  String get embassyTplId => 'Template id';

  @override
  String get embassyTplName => 'Name';

  @override
  String get embassyTplPurpose => 'Purpose (optional)';

  @override
  String get embassyTplFormat => 'Format';

  @override
  String get embassyTplMaxBytes => 'Largest report (bytes)';

  @override
  String get embassyTplSchema => 'JSON Schema (draft 2020-12)';

  @override
  String get embassyTplCsvColumns =>
      'CSV columns, one per line as name:type; end the type with * for a required column';

  @override
  String get embassyTplExample =>
      'Example report (checked against the template, not stored)';

  @override
  String get embassyTplSave => 'Save version';

  @override
  String get embassyTplNewVersion => 'New version';

  @override
  String embassyTplVersion(int version) {
    return 'v$version';
  }

  @override
  String get embassyTplHashOk => 'Hash checked';

  @override
  String get embassyTplHashBad => 'Hash mismatch';

  @override
  String get embassyTplBadJson => 'The schema or example is not valid JSON.';

  @override
  String get embassyTplFromFile => 'Fill from CSV or Excel';

  @override
  String get embassyTplFromFileHint =>
      'Only the columns are read; the rows are not stored.';

  @override
  String get embassyTplFileTooLarge =>
      'The file is larger than 5 MB. A few example rows are enough.';

  @override
  String embassyTplFileRead(String file, int columns, int rows) {
    return '$file: $columns columns read from $rows rows';
  }

  @override
  String get embassyTplSheet => 'Sheet';

  @override
  String get embassyTplHeaderRow => 'Header row';

  @override
  String get embassyTplColumns => 'Columns';

  @override
  String get embassyTplColumnName => 'Column name';

  @override
  String get embassyTplEditAsText => 'Edit as text';

  @override
  String get embassyTplEditAsList => 'Edit as list';

  @override
  String get embassyTplDuplicateColumn =>
      'Two columns have the same name. Give each its own.';

  @override
  String get embassyTplAddColumn => 'Add column';

  @override
  String get embassyTplRemoveColumn => 'Remove column';

  @override
  String get embassyTplRequired => 'Required';

  @override
  String get embassyTplTypeText => 'Text';

  @override
  String get embassyTplTypeInt => 'Whole number';

  @override
  String get embassyTplTypeNumber => 'Number (1.5)';

  @override
  String get embassyTplTypeDecimal => 'Number (1,5)';

  @override
  String get embassyTplTypeDate => 'Date (YYYY-MM-DD)';

  @override
  String get embassyTplTypeBool => 'True or false';

  @override
  String embassyTplSample(String value) {
    return 'Example: $value';
  }

  @override
  String embassyTplSeparators(String delimiter, String decimal) {
    return 'Delimiter: $delimiter   Decimal separator: $decimal';
  }

  @override
  String get embassyTplTab => 'tab';

  @override
  String get embassyTplNoteCode =>
      'Digits with a leading zero or too many digits; kept as text.';

  @override
  String get embassyTplNoteDateFormat =>
      'The report will write these dates as YYYY-MM-DD.';

  @override
  String get embassyTplNoteDateTime =>
      'Dates carry a time, so text was chosen.';

  @override
  String get embassyTplNoteBoolWords =>
      'The report will write true or false instead of yes or no.';

  @override
  String get embassyTplNoteEmpty => 'No row has a value here. Check the type.';

  @override
  String get embassyTplNoteMixed =>
      'The values are of different kinds, so text was chosen.';

  @override
  String get embassyTplNoteAmbiguous =>
      'A value like 1.234 or 1,234 can be read two ways. Check the type.';

  @override
  String get embassyTplNoteUnnamed =>
      'The header cell was empty. Give the column a name.';

  @override
  String get embassyTplNoteDuplicate =>
      'The same name was used before, so a number was added.';

  @override
  String get embassyTplNotePersonal =>
      'The values look like personal data. Remove the column if the partner does not need it.';

  @override
  String get embassyTplNoteTotalRow =>
      'Total or remark rows at the end were left out.';

  @override
  String get embassyTplNoteNoRows =>
      'There are no rows under the header. Check the types.';

  @override
  String get embassyTplNoteHeader =>
      'The header row could not be told for certain. Check it.';

  @override
  String get embassyTplNoteTwoHeader => 'Two header rows were joined.';

  @override
  String get embassyRunStateRunning => 'Running';

  @override
  String get embassyRunStatePending => 'Waiting for approval';

  @override
  String get embassyRunStateApproved => 'Approved';

  @override
  String get embassyRunStateDelivering => 'Delivering';

  @override
  String get embassyRunStateDelivered => 'Delivered';

  @override
  String get embassyRunStateRejected => 'Rejected';

  @override
  String get embassyRunStateFailed => 'Failed';

  @override
  String get embassyRunStateDryRun => 'Dry run';

  @override
  String get embassyRunFailInterrupted => 'The node restarted during the run.';

  @override
  String get embassyRunFailToolErrors => 'Three tool calls in a row failed.';

  @override
  String get embassyRunFailTurnTimeout => 'A model turn timed out twice.';

  @override
  String get embassyRunFailModel => 'The model call failed.';

  @override
  String get embassyRunFailSchema =>
      'The report did not fit the template, even after one repair.';

  @override
  String get embassyRunFailEgress =>
      'The report broke the agreement\'s data rules, even after one repair.';

  @override
  String get embassyRunFailTools => 'The node could not read the tool list.';

  @override
  String get embassyRunFailNoToolCall =>
      'The agent finished without calling any allowed tool, so its report was not trusted.';

  @override
  String get embassyRunFailSandbox =>
      'The report document could not be written in the sandbox, so the run was stopped.';

  @override
  String embassyRunAssignment(int id) {
    return 'Assignment $id';
  }

  @override
  String embassyRunToolCalls(int count) {
    return '$count tool calls';
  }

  @override
  String get embassyRunNoCalls => 'No tool calls.';

  @override
  String embassyRunCallBytes(int args, int result) {
    return '$args B in, $result B out';
  }

  @override
  String embassyRunCallMs(int ms) {
    return '$ms ms';
  }

  @override
  String get embassyRunCallError => 'error';

  @override
  String embassyRunViolation(String kind, String path) {
    return '$kind at $path';
  }

  @override
  String get embassyRunEmpty => 'No runs yet.';

  @override
  String get embassyRunDisabled => 'Local execution is disabled on this node';

  @override
  String get embassyRunRequester =>
      'This node requests reports from other nodes. Runs take place on the provider node.';

  @override
  String get embassyRunDeliveryHint => 'Track incoming reports in Delivery.';

  @override
  String get embassyRunViewDelivery => 'View deliveries';

  @override
  String get embassyRunDetails => 'Run';

  @override
  String get embassyRunModel => 'Model';

  @override
  String get embassyRunStarted => 'Started';

  @override
  String get embassyRunFinished => 'Finished';

  @override
  String get embassyRunRerunOf => 'Rerun of';

  @override
  String get embassyRunContentHash => 'Content hash';

  @override
  String get embassyRunTraceDigest => 'Trace digest';

  @override
  String get embassyRunPromptHash => 'Prompt hash';

  @override
  String get embassyRunSummary => 'Summary';

  @override
  String get embassyRunTrace => 'Tool calls (digests only)';

  @override
  String get embassyBindTitleSection => 'Agent for this agreement';

  @override
  String get embassyBindNoTools =>
      'No tool here is open to agents. Allow at least one on the Tools page.';

  @override
  String get embassyBindMaxTurns => 'Turn limit';

  @override
  String get embassyBindCron => 'Schedule (cron, optional)';

  @override
  String get embassyBindTitle => 'Title (optional)';

  @override
  String get embassyBindCta => 'Bind and dry run';

  @override
  String get embassyBindDryRunPassed =>
      'The dry run passed. Real runs are enabled.';

  @override
  String get embassyBindDryRunFailed =>
      'The dry run did not pass, so real runs stay off. Fix the cause and dry run again.';

  @override
  String get embassyBindRunNow => 'Run now';

  @override
  String get embassyBindDryRunAgain => 'Dry run again';

  @override
  String get embassyBindSeeRuns => 'See runs';

  @override
  String get embassyBindRunStarted =>
      'The run started. Its report appears under Runs when it finishes.';

  @override
  String get paginationLabel => 'Pagination';

  @override
  String get paginationPrevious => 'Previous page';

  @override
  String get paginationNext => 'Next page';

  @override
  String paginationPage(int page) {
    return 'Page $page';
  }

  @override
  String paginationPageOf(int page, int pages) {
    return '$page / $pages';
  }

  @override
  String paginationRange(int from, int to, int total) {
    return '$from–$to of $total';
  }

  @override
  String get embassyEventNodeRegistered => 'Node registered';

  @override
  String get embassyEventNodeUpdated => 'Node updated';

  @override
  String get embassyEventNodeSettingsUpdated => 'Node settings updated';

  @override
  String get embassyEventNodeShutdown => 'Node shut down';

  @override
  String get embassyEventOfficerChangeProposed => 'Officer change proposed';

  @override
  String get embassyEventOfficerChangeSubmitted => 'Officer change submitted';

  @override
  String get embassyEventOfficerProposalCancelled =>
      'Officer proposal cancelled';

  @override
  String get embassyEventOfficerSet => 'Officer role updated';

  @override
  String get embassyEventNodeFreezeSubmitted => 'Freeze request submitted';

  @override
  String get embassyEventNodeFrozen => 'Node frozen';

  @override
  String get embassyEventVaultUnlocked => 'Vault unlocked';

  @override
  String get embassyEventRunStarted => 'Run started';

  @override
  String get embassyEventRunTurn => 'Agent ran a step';

  @override
  String get embassyEventRunSkipped => 'Run skipped';

  @override
  String get embassyEventRunFinished => 'Run finished';

  @override
  String get embassyEventRunFailed => 'Run failed';

  @override
  String get embassyEventReportValidated => 'Report validated';

  @override
  String get embassyEventValidationFailed => 'Validation failed';

  @override
  String get embassyEventReportPending => 'Report awaiting approval';

  @override
  String get embassyEventApprovalReminder => 'Approval reminder';

  @override
  String get embassyEventReportVoided => 'Report voided';

  @override
  String get embassyEventReportAnchored => 'Report written to chain';

  @override
  String get embassyEventDeliveryAttempt => 'Delivery attempted';

  @override
  String get embassyEventReportDelivered => 'Report delivered';

  @override
  String get embassyEventDeliveryBlocked => 'Delivery blocked';

  @override
  String get embassyEventDeliveryDead => 'Delivery attempts exhausted';

  @override
  String get embassyEventDeliveryRetryScheduled => 'Delivery retry scheduled';

  @override
  String get embassyEventOutboxRetried => 'Outgoing message requeued';

  @override
  String get embassyEventReportVerified => 'Incoming report verified';

  @override
  String get embassyEventReportDisputed => 'Report disputed';

  @override
  String get embassyEventReportSchemaViolation => 'Report schema violation';

  @override
  String get embassyEventAgreementProposed => 'Agreement proposed';

  @override
  String get embassyEventAgreementAccepted => 'Agreement accepted';

  @override
  String get embassyEventAgreementRejected => 'Agreement rejected';

  @override
  String get embassyEventAgreementCancelled => 'Agreement cancelled';

  @override
  String get embassyEventAgreementExpired => 'Agreement expired';

  @override
  String get embassyEventAgreementActivated => 'Agreement activated';

  @override
  String get embassyEventAgreementStateChanged => 'Agreement status changed';

  @override
  String get embassyEventAgreementSuspended => 'Agreement suspended';

  @override
  String get embassyEventAgreementResumed => 'Agreement resumed';

  @override
  String get embassyEventAgreementTermsMismatch => 'Agreement terms mismatch';

  @override
  String get embassyEventAgreementChangeRequested =>
      'Agreement change requested';

  @override
  String get embassyEventPeerPairExpired => 'Pairing expired';

  @override
  String get embassyEventPeerPaired => 'Peer paired';

  @override
  String get embassyEventPeerRejected => 'Peer rejected';

  @override
  String get embassyEventPeerRevoked => 'Peer access revoked';

  @override
  String get embassyEventPeerMessageDelivered => 'Peer message delivered';

  @override
  String get embassyEventLinkProposed => 'Tool link proposed';

  @override
  String get embassyEventLinkCountered => 'Link counteroffer submitted';

  @override
  String get embassyEventLinkRejected => 'Link rejected';

  @override
  String get embassyEventLinkActivated => 'Link activated';

  @override
  String get embassyEventLinkGrantSet => 'Link permission updated';

  @override
  String get embassyEventLinkRevoked => 'Link access revoked';

  @override
  String get embassyEventJobCreated => 'Job created';

  @override
  String get embassyEventJobAccepted => 'Job accepted';

  @override
  String get embassyEventJobRejected => 'Job rejected';

  @override
  String get embassyEventJobCompleted => 'Job completed';

  @override
  String get embassyEventStatusMessageSent => 'Status message sent';

  @override
  String embassyApprovedTotal(int count) {
    return 'Approved reports · $count';
  }

  @override
  String embassyRejectedTotal(int count) {
    return 'Rejected reports · $count';
  }

  @override
  String get embassyOfficerInbox =>
      'An Officer decides on a peer\'s tool request before the tool runs.';

  @override
  String get embassyOperatorInbox =>
      'Review pending jobs and set rules for each peer in Policies.';

  @override
  String get embassyPolicySaved => 'Rule saved.';

  @override
  String get embassyPolicyDeleted => 'Rule deleted.';

  @override
  String get embassyNodeNavApprovals => 'Report approvals';

  @override
  String get embassyRunStateAnchoring => 'Writing to chain';

  @override
  String get embassyRunStateVoid => 'Void';

  @override
  String get embassyRunStateTampered => 'Tampered';

  @override
  String get embassyAppQueueLede =>
      'Once an Officer signs, the hash goes on chain and the report is sent.';

  @override
  String embassyAppQueueCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count reports waiting for approval',
      one: '1 report waiting for approval',
      zero: 'No pending reports',
    );
    return '$_temp0';
  }

  @override
  String get embassyAppQueueEmpty => 'No reports waiting for approval.';

  @override
  String embassyAppPageStatus(int page, int totalPages, int total) {
    return 'Page $page of $totalPages ($total total)';
  }

  @override
  String get embassyAppPrevPage => 'Previous';

  @override
  String get embassyAppNextPage => 'Next';

  @override
  String get embassyAppRefresh => 'Refresh';

  @override
  String get embassyAppOfficerOnly =>
      'Only an Officer may review raw report content or sign report decisions.';

  @override
  String get embassyAppBackToQueue => 'Approval queue';

  @override
  String get embassyAppVerificationSection => 'Checks';

  @override
  String get embassyAppSchemaOk => 'Schema valid';

  @override
  String get embassyAppSchemaFail => 'Schema failed';

  @override
  String get embassyAppEgressOk => 'Egress clean';

  @override
  String get embassyAppEgressFail => 'Egress violation';

  @override
  String get embassyAppHashOk => 'Report hash checked';

  @override
  String get embassyAppHashMismatch => 'Report hash mismatch';

  @override
  String get embassyAppHashUnavailable => 'Report hash unavailable';

  @override
  String get embassyAppContentSection => 'Report content (Officer only)';

  @override
  String get embassyAppContentEmpty => 'No raw report content returned.';

  @override
  String embassyAppContentMeta(
      String format, int bytes, int page, int totalPages) {
    return '$format · $bytes B · page $page / $totalPages';
  }

  @override
  String get embassyAppCoverageSection => 'Template coverage';

  @override
  String embassyAppCoverageSummary(
      String name, int version, int covered, int expected) {
    return '$name v$version · $covered / $expected fields covered';
  }

  @override
  String embassyAppCoverageMissingReq(int count) {
    return '$count required missing';
  }

  @override
  String embassyAppCoverageExtra(int count) {
    return '$count extra';
  }

  @override
  String get embassyAppCoverageCovered => 'Covered';

  @override
  String get embassyAppCoverageMissingRequired => 'Missing (required)';

  @override
  String get embassyAppCoverageMissingOptional => 'Missing (optional)';

  @override
  String get embassyAppCoverageExtraField => 'Extra';

  @override
  String get embassyAppCoverageNoTemplate =>
      'Template definition not loaded on this node; coverage diff unavailable.';

  @override
  String get embassyAppCoverageParseError =>
      'Report content could not be parsed against the template format.';

  @override
  String get embassyAppReportHashLabel => 'Report hash (contentHash)';

  @override
  String get embassyAppOnchainReportId => 'On-chain report id';

  @override
  String get embassyAppFormatLabel => 'Format';

  @override
  String get embassyAppTemplateHashLabel => 'Template hash';

  @override
  String get embassyAppRerunCountLabel => 'Rerun count';

  @override
  String get embassyAppDecisionByLabel => 'Decided by';

  @override
  String get embassyAppDecisionSection => 'Officer decision';

  @override
  String get embassyAppReasonLabel => 'Reason (required to reject or rerun)';

  @override
  String get embassyAppReasonRequired =>
      'Enter a short reason before rejecting or requesting a rerun.';

  @override
  String get embassyAppApproveCta => 'Approve';

  @override
  String get embassyAppRejectCta => 'Reject';

  @override
  String get embassyAppRejectRerunCta => 'Reject & rerun';

  @override
  String get embassyAppSignReport => 'Report';

  @override
  String get embassyAppSignReportHash => 'Report hash';

  @override
  String get embassyAppSignReason => 'Reason';

  @override
  String get embassyAppApprovedNotice =>
      'Approval signed. The node writes the report hash to the chain, then delivers the report.';

  @override
  String get embassyAppRejectedNotice =>
      'Report rejected. It will not be delivered.';

  @override
  String get embassyAppRerunNotice =>
      'Report rejected and a new run was queued.';

  @override
  String get embassyAppViewRerunCta => 'Open new run';

  @override
  String get embassyAppTamperWarning =>
      'Local hash check failed: the report content does not match reportHash. Signing is blocked.';

  @override
  String get embassyNodeNavDelivery => 'Delivery';

  @override
  String get embassyDlvLede =>
      'Track outbound delivery retries and inspect verified inbound reports on this node.';

  @override
  String get embassyDlvTabOutbox => 'Outbound queue';

  @override
  String get embassyDlvTabInbound => 'Inbound queue';

  @override
  String get embassyOutboxEmpty =>
      'No outbound envelopes in the delivery queue.';

  @override
  String get embassyOutboxFilterStatus => 'Delivery status';

  @override
  String get embassyOutboxStatePending => 'Pending';

  @override
  String get embassyOutboxStateDelivering => 'Delivering';

  @override
  String get embassyOutboxStateDelivered => 'Delivered';

  @override
  String get embassyOutboxStateDead => 'Dead';

  @override
  String embassyOutboxAttempts(int attempts, int maxAttempts) {
    return 'Attempts $attempts/$maxAttempts';
  }

  @override
  String embassyOutboxNextAttempt(String when) {
    return 'Next retry $when';
  }

  @override
  String get embassyOutboxDueNow => 'Due on next sweep';

  @override
  String get embassyOutboxRetryCta => 'Retry';

  @override
  String get embassyOutboxRetryQueued => 'Envelope re-queued for delivery.';

  @override
  String get embassyOutboxOperatorOnlyRetry =>
      'Only an Operator can retry dead deliveries.';

  @override
  String embassyOutboxDeadAlert(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count dead envelopes need operator retry',
      one: '1 dead envelope needs operator retry',
    );
    return '$_temp0';
  }

  @override
  String embassyOutboxSummary(
      int pending, int delivering, int delivered, int dead) {
    return 'Pending $pending · Delivering $delivering · Delivered $delivered · Dead $dead';
  }

  @override
  String get embassyInbEmpty => 'No inbound reports received yet.';

  @override
  String get embassyInbFilterStatus => 'Verification status';

  @override
  String get embassyInbStateVerified => 'Verified';

  @override
  String get embassyInbStateViolations => 'Verified (violations)';

  @override
  String get embassyInbStateDisputed => 'Disputed';

  @override
  String embassyInbSender(String sender) {
    return 'From $sender';
  }

  @override
  String get embassyInbBackToList => 'Inbound reports';

  @override
  String get embassyInbBadgeHashOk => 'On-chain record verified';

  @override
  String get embassyInbBadgeHashMismatch =>
      'Does not match the on-chain record';

  @override
  String get embassyInbBadgeHashPending => 'No on-chain record';

  @override
  String get embassyInbBadgeReceiptOk => 'Receipt confirmed';

  @override
  String get embassyInbBadgeManualDispute => 'Manually disputed';

  @override
  String get embassyInbBadgeDisputed => 'Disputed on chain';

  @override
  String get embassyInbBadgeChainPending => 'Chain settlement pending';

  @override
  String get embassyInbBadgeInLore => 'In local Lore';

  @override
  String get embassyInbBadgeNotInLore => 'Not in local Lore';

  @override
  String get embassyInbDownloadSection => 'Verified report download';

  @override
  String get embassyExcelOpen => 'Open in Excel';

  @override
  String get embassyExcelDownload => 'Download Excel';

  @override
  String get embassyExcelOpenFailed =>
      'The Excel view could not be opened. Your browser may have blocked the new tab.';

  @override
  String get embassyInbDownloadCta => 'Download report';

  @override
  String embassyInbDownloadReady(String filename) {
    return 'Downloaded $filename (verified on this node).';
  }

  @override
  String get embassyInbDownloadVerifiedOnly =>
      'Only fully verified reports without schema violations can be downloaded.';

  @override
  String get embassyInbDownloadOfficerOnly =>
      'Only an Officer may download raw report content, add reports to local Lore, or file a dispute.';

  @override
  String get embassyInbLoreSection => 'Local Lore';

  @override
  String get embassyInbLoreToggleLabel => 'Add this report to local Lore';

  @override
  String get embassyInbLoreDataStaysNote =>
      'Data stays on this node. Adding a report to Lore indexes it only in this node\'s local search store — nothing is sent to the cloud or shared with other nodes.';

  @override
  String get embassyInbLoreVerifiedOnly =>
      'Only fully verified reports can be added to local Lore.';

  @override
  String get embassyInbLoreAgreementDisabled =>
      'Local Lore is turned off for this agreement. Enable it below first — indexed data still stays strictly on this node.';

  @override
  String get embassyInbLoreOffForAgreement => 'Off for this agreement';

  @override
  String get embassyInbLoreStaysHere => 'Data stays on this node.';

  @override
  String get embassyReaderVerification => 'Verification';

  @override
  String get embassyReaderFacts => 'Details';

  @override
  String get embassyInbLoreEnableAgreementCta =>
      'Enable local Lore for agreement';

  @override
  String get embassyInbLoreAgreementEnabledNotice =>
      'Local Lore enabled for this agreement (data stays on this node).';

  @override
  String embassyInbLoreAddedNotice(int chunks) {
    return 'Added to local Lore ($chunks chunks). Data stays on this node.';
  }

  @override
  String get embassyInbLoreRemovedNotice =>
      'Removed from local Lore. The encrypted envelope remains stored on this node.';

  @override
  String get embassyInbLoreSearchSection => 'Search local Lore';

  @override
  String get embassyInbLoreSearchLabel =>
      'Search indexed inbound reports on this node';

  @override
  String get embassyInbLoreSearchCta => 'Search';

  @override
  String get embassyInbLoreSearchEmpty =>
      'No local Lore chunks matched this query.';

  @override
  String embassyInbLoreChunkMeta(String report, int chunk) {
    return 'Report $report · chunk #$chunk';
  }

  @override
  String get embassyInbDisputeSection => 'Dispute';

  @override
  String get embassyInbDisputeReasonLabel => 'Dispute reason (required)';

  @override
  String get embassyInbDisputeReasonRequired =>
      'Enter a short reason before submitting a dispute.';

  @override
  String get embassyInbDisputeCta => 'Dispute report';

  @override
  String get embassyInbDisputeSignAction => 'Manual dispute';

  @override
  String embassyInbDisputePendingNotice(String taskId) {
    return 'Manual dispute signed and queued for chain submission ($taskId).';
  }

  @override
  String embassyInbDisputeConfirmedNotice(String txHash) {
    return 'Dispute confirmed on chain ($txHash).';
  }

  @override
  String get embassyInbDisputeRecordedNotice =>
      'Dispute recorded for this report.';

  @override
  String get embassyInbDisputeAlreadyFinal =>
      'This report is already disputed on chain.';

  @override
  String get embassyInbDisputeCleanInfo =>
      'This report passed hash and schema checks. Manual disputes are only available for confirmed receipts with schema violations.';

  @override
  String get embassyInbDisputeReceiptHint =>
      'Manual dispute requires a finalized on-chain receipt.';

  @override
  String get embassyInbDetailsSection => 'Verification details';

  @override
  String get embassyInbSenderLabel => 'Provider node';

  @override
  String get embassyInbReceivedHashLabel => 'Received hash';

  @override
  String get embassyInbRecomputedHashLabel => 'Recomputed hash';

  @override
  String get embassyInbAnchoredHashLabel => 'Hash on chain';

  @override
  String get embassyInbReceiptTxLabel => 'Receipt tx';

  @override
  String get embassyInbDisputeTxLabel => 'Dispute tx';

  @override
  String get embassyInbManualDisputeTxLabel => 'Manual dispute tx';

  @override
  String get embassyAuditFromDate => 'Start date';

  @override
  String get embassyAuditToDate => 'End date';

  @override
  String get embassyAuditClearFilters => 'Clear';

  @override
  String get embassyAuditInvalidDate =>
      'Enter a valid date (YYYY-MM-DD or RFC 3339).';

  @override
  String embassyAuditLoadedCount(int loaded) {
    return 'Showing $loaded entries';
  }

  @override
  String get embassyAuditVerifyCta => 'Verify integrity';

  @override
  String get embassyAuditFormatJsonl => 'Signed JSONL';

  @override
  String get embassyAuditFormatJson => 'Signed JSON';

  @override
  String get embassyAuditFormatCsv => 'Signed CSV';

  @override
  String get embassyAuditExportCta => 'Export';

  @override
  String get embassyAuditVerifyExportRoleNote =>
      'Verify integrity and signed export are available to Owner, Operator, and Auditor roles.';

  @override
  String get embassySessionBadge => 'Show the unread count during this session';

  @override
  String get embassyPartialAudit =>
      'Local entries are consistent. Chain verification is incomplete. Check connectivity and finalised events.';

  @override
  String embassyAuditVerifyOk(int checked) {
    return 'Integrity verified: $checked entries checked with an intact hash chain.';
  }

  @override
  String embassyAuditVerifyBroken(int idx, int checked) {
    return 'Tamper detected at entry #$idx ($checked entries checked before failure).';
  }

  @override
  String embassyAuditVerifyFailedGeneric(int checked) {
    return 'Integrity check failed ($checked entries checked).';
  }

  @override
  String embassyAuditChainMatch(int idx, String head) {
    return 'The local log matches on-chain record #$idx ($head).';
  }

  @override
  String embassyAuditChainMismatch(
      String chainHead, int idx, String anchorHead) {
    return 'The local log does not match the on-chain record (on chain: $chainHead, local #$idx: $anchorHead).';
  }

  @override
  String get embassyAuditChainNotAnchored =>
      'The audit log is not on chain yet.';

  @override
  String get embassyAuditBrokenBadge => 'Tampered';

  @override
  String embassyAuditExportReady(String filename, int count) {
    return 'Exported $filename ($count entries, Ed25519 signed).';
  }

  @override
  String embassyAuditDetailTitle(int idx) {
    return 'Audit entry #$idx';
  }

  @override
  String get embassyAuditDetailEvent => 'Event';

  @override
  String get embassyAuditDetailTimestamp => 'Timestamp';

  @override
  String get embassyAuditDetailActor => 'Actor';

  @override
  String get embassyAuditDetailRefsSection => 'Payload references';

  @override
  String get embassyAuditDetailNoRefs => 'No payload references on this entry.';

  @override
  String get embassyAuditDetailChainSection => 'Hash chain';

  @override
  String get embassyAuditDetailPrevHash => 'Previous hash (prev_hash)';

  @override
  String get embassyAuditDetailEntryHash => 'Entry hash (entry_hash)';

  @override
  String get embassyAuditDetailGenesis => 'Genesis entry (chain start)';

  @override
  String get embassyAuditDetailBrokenWarning =>
      'This entry was flagged as broken by Verify integrity.';

  @override
  String get embassyAuditAlertSse =>
      'An integrity check found a problem. Run Verify integrity to see the details.';

  @override
  String get embassyNodeNavLinksJobs => 'Job approvals';

  @override
  String get embassyLjLede =>
      'Sign inbound job approvals with an Officer wallet and set per-peer job policies. Tool links are on the Tools page.';

  @override
  String get embassyLjTabLinks => 'Tool links';

  @override
  String get embassyLjTabJobs => 'Tool calls';

  @override
  String get embassyLjTabInbox => 'Pending jobs';

  @override
  String get embassyLjOperatorOnlyWrite =>
      'Only an Operator can propose, negotiate, grant, or revoke tool links and send tool calls.';

  @override
  String get embassyLjOfficerOnlyDecide =>
      'Only an Officer can approve inbound jobs, with a wallet signature.';

  @override
  String get embassyLjSignJob => 'On-chain job id';

  @override
  String get embassyLjSignTool => 'Tool';

  @override
  String get embassyLjSignPeer => 'Caller node';

  @override
  String get embassyLjSignReasonCode => 'Reason code';

  @override
  String get embassyLjSignNote => 'Officer note';

  @override
  String get embassyLjApproveAction => 'Approve inbound job';

  @override
  String get embassyLjRejectAction => 'Reject inbound job';

  @override
  String embassyLjDecisionApplied(String status) {
    return 'Signed job decision recorded ($status).';
  }

  @override
  String get embassyLjNoJobs => 'No tool calls recorded on this node yet.';

  @override
  String get embassyLjDirectionOut => 'Outbound';

  @override
  String get embassyLjDirectionIn => 'Inbound';

  @override
  String get embassyNodeNavSettings => 'Settings';

  @override
  String get embassySettingsIdentity => 'Node identity';

  @override
  String get embassySettingsCritical => 'Key and registration actions';

  @override
  String get embassySettingsCurrent => 'In use now';

  @override
  String get embassySettingsChange => 'Change';

  @override
  String get embassySettingsKeyRow => 'Encryption key';

  @override
  String get embassySettingsKeyRowDesc => 'A new key is published on chain.';

  @override
  String get embassySettingsRegistryRow => 'Registry entry';

  @override
  String get embassySettingsRegistryRowDesc =>
      'Other nodes can no longer find this node or send it jobs.';

  @override
  String get embassySettingsNodeAddress => 'Node address';

  @override
  String get embassySettingsAddRange => 'Add network';

  @override
  String get embassySettingsRemoveRange => 'Remove network';

  @override
  String get embassySettingsHealthOnly =>
      'This node only reports the running model’s health. The new settings were not tested.';

  @override
  String get embassySettingsWaiting => 'Restart pending';

  @override
  String get embassySettingsTitle => 'Node settings';

  @override
  String get embassySettingsLede =>
      'Configure the local language model, default tool data classification, allow-listed CIDRs, notification channels, and review on-chain Officer roles.';

  @override
  String get embassySettingsLoadError => 'Could not load node settings.';

  @override
  String get embassySettingsRetry => 'Retry';

  @override
  String get embassySettingsReadOnlyOwner =>
      'Viewing as Owner (read-only). Only an Operator can edit these settings.';

  @override
  String get embassySettingsRestartNotice =>
      'Saved changes will apply when the node restarts.';

  @override
  String get embassySettingsSavedBanner => 'Settings saved.';

  @override
  String get embassySettingsSectionLlm => 'Language model';

  @override
  String get embassySettingsCredentialLockedNote =>
      'Provider and endpoint URL are locked by your deployment. You can change the model ID.';

  @override
  String get embassySettingsProviderLabel => 'Provider';

  @override
  String get embassySettingsProviderDesc =>
      'Local Ollama or Foundry Local is recommended for on-prem execution.';

  @override
  String get embassySettingsProviderOllama => 'Ollama (local)';

  @override
  String get embassySettingsProviderFoundry => 'Foundry Local (local)';

  @override
  String get embassySettingsProviderOpenAiCompat => 'OpenAI-compatible';

  @override
  String get embassySettingsProviderOpenAi => 'OpenAI (cloud)';

  @override
  String get embassySettingsProviderAnthropic => 'Anthropic Claude (cloud)';

  @override
  String get embassySettingsProviderStub => 'Stub (deterministic test mode)';

  @override
  String get embassySettingsBaseUrlLabel => 'Server URL';

  @override
  String get embassySettingsBaseUrlHelper =>
      'HTTP(S) URL without credentials, query parameters, or fragments.';

  @override
  String get embassySettingsBaseUrlInvalid =>
      'Enter a valid http:// or https:// URL without credentials, query, or fragment.';

  @override
  String get embassySettingsBaseUrlRequired => 'Enter the server URL.';

  @override
  String get embassySettingsModelLabel => 'Model ID';

  @override
  String get embassySettingsModelHelper =>
      'Example: phi-3.5-mini, llama3.1:8b, or sonnet.';

  @override
  String get embassySettingsModelInvalid =>
      'Enter a model ID (1–200 characters).';

  @override
  String get embassySettingsCloudFlagLabel => 'Allow cloud LLM';

  @override
  String get embassySettingsCloudFlagDesc =>
      'Cloud access also requires permission in the agreement.';

  @override
  String get embassySettingsCloudActiveWarning =>
      'Cloud LLM opt-in is enabled. Prompts and tool outputs may leave the node.';

  @override
  String get embassySettingsCloudRequiredWarning =>
      'Allow cloud access or choose a local server.';

  @override
  String get embassySettingsCloudDialogTitle => 'Enable cloud LLM opt-in?';

  @override
  String get embassySettingsCloudDialogWarning =>
      'Embassy\'s core privacy rule is that raw data never leaves the provider node. Enabling cloud LLM allows execution prompts to be sent to an external model host when an agreement permits it.';

  @override
  String get embassySettingsCloudStep1Title =>
      'Step 1 — Acknowledge external data transfer';

  @override
  String get embassySettingsCloudStep1Desc =>
      'I understand that enabling cloud LLM permits prompt data to leave this node.';

  @override
  String embassySettingsCloudStep2Label(String keyword) {
    return 'Step 2 — Type $keyword to confirm';
  }

  @override
  String get embassySettingsCloudConfirmButton => 'Enable cloud LLM';

  @override
  String get embassySettingsTestLlm => 'Test connection';

  @override
  String embassySettingsLlmTestOk(int ms, int count) {
    return 'Connection succeeded in $ms ms ($count models reported).';
  }

  @override
  String embassySettingsLlmTestModelMissing(String model, int count, int ms) {
    return 'Endpoint reachable in $ms ms ($count models), but \"$model\" was not listed.';
  }

  @override
  String embassySettingsLlmTestAuthFailed(int status) {
    return 'Endpoint reachable, but authentication failed (HTTP $status).';
  }

  @override
  String embassySettingsLlmTestFailed(String status) {
    return 'LLM probe reported status: $status.';
  }

  @override
  String get embassySettingsSectionDataClass => 'Data and network';

  @override
  String get embassySettingsDataClassDesc =>
      'The default applies to newly imported tools.';

  @override
  String get embassySettingsDefaultClassLabel => 'Default data class';

  @override
  String get embassySettingsDefaultClassHint =>
      'Confidential tools are never exposed to agents.';

  @override
  String get embassySettingsDataClassAuto => 'Automatic (spec heuristics)';

  @override
  String get embassySettingsCidrsLabel => 'Allowed networks (CIDR)';

  @override
  String get embassySettingsCidrsHelper =>
      'Add one IP prefix per row, for example 10.0.0.0/8.';

  @override
  String embassySettingsCidrsInvalid(String cidr) {
    return 'Invalid CIDR prefix: $cidr';
  }

  @override
  String get embassySettingsEmailEnabled => 'Enabled';

  @override
  String get embassySettingsEmailDisabled => 'Disabled';

  @override
  String get embassySettingsSectionOfficers => 'Permissions';

  @override
  String get embassySettingsOfficersDesc =>
      'Only active Officers can sign agreements and approve reports.';

  @override
  String get embassySettingsOfficerActive => 'Active';

  @override
  String get embassySettingsOfficerRevoked => 'Revoked';

  @override
  String embassySettingsOfficerBlock(int block) {
    return 'Finalized at block #$block';
  }

  @override
  String get embassySettingsOfficersUnavailable =>
      'This node cannot read the Officer list from the chain.';

  @override
  String get embassySettingsOfficersEmpty =>
      'No Officers recorded on chain yet.';

  @override
  String get embassySettingsBackToSettings => 'Back to Settings';

  @override
  String get embassySettingsUnsavedHint => 'You have unsaved changes.';

  @override
  String get embassySettingsReset => 'Discard changes';

  @override
  String get embassySettingsSave => 'Save';

  @override
  String get embassyNodeLiveReconnecting => 'Reconnecting…';

  @override
  String get embassyNodeLiveConnecting => 'Connecting…';

  @override
  String get embassyNodeReconnectBanner =>
      'Live updates disconnected — reconnecting…';

  @override
  String embassyNodeReconnectBannerWithCursor(String id) {
    return 'Live updates disconnected — reconnecting from event #$id…';
  }

  @override
  String get embassyNodeReconnectNow => 'Reconnect now';

  @override
  String get embassyRunLiveTitle => 'Live progress';

  @override
  String get embassyRunLiveStreaming => 'Streaming live';

  @override
  String get embassyRunLiveEventStarted => 'Run started';

  @override
  String get embassyRunLiveEventTurn => 'Agent turn';

  @override
  String get embassyRunLiveEventValidated => 'Report validated';

  @override
  String get embassyRunLiveEventFinished => 'Run finished';

  @override
  String get embassyRunLiveEventFailed => 'Run failed';

  @override
  String get embassyRunLiveEventPending => 'Queued for Officer approval';

  @override
  String get embassyRunLiveEventDecided => 'Officer decision recorded';

  @override
  String get embassyRunLiveEventAnchored => 'Written to chain';

  @override
  String get embassyRunLiveEventDelivery => 'Delivery update';

  @override
  String embassyRunLiveTurnNum(String turn) {
    return 'Turn $turn';
  }

  @override
  String get embassySignSummaryWho => 'Signer (Who)';

  @override
  String get embassySignSummaryWhat => 'Action (What)';

  @override
  String get embassySignSummaryNode => 'Target node';

  @override
  String get embassySignActionRegisterNode =>
      'Register node on EmbassyRegistry v2';

  @override
  String embassySignActionAddOfficer(String wallet) {
    return 'Grant Officer role to $wallet';
  }

  @override
  String embassySignActionRemoveOfficer(String wallet) {
    return 'Revoke Officer role from $wallet';
  }

  @override
  String get embassySignActionFreezeNode =>
      'Emergency freeze node (stops all operations)';

  @override
  String get embassySignNoGasNote =>
      'Owner and Officer wallets pay zero gas — only the node Operator submits transactions.';

  @override
  String get embassyNetworkMonadSwitchHint =>
      'EIP-712 signatures require your wallet to be on Monad Testnet (10143). No MON funds are required.';

  @override
  String get embassyOfficersStatusUnregistered =>
      'This node is not registered on chain.';

  @override
  String get embassyOfficersOwnerBackupNote =>
      'Keep the seed phrase backed up offline. If this wallet is lost, Officers cannot be changed and the node cannot be frozen.';

  @override
  String get embassyOfficersBadgeAwaitingOwner => 'Awaiting Owner signature';

  @override
  String get embassyOfficersBadgePendingChain => 'Pending on chain';

  @override
  String get embassyOfficersActionGrant => 'Add Officer';

  @override
  String get embassyOfficersActionRevoke => 'Remove Officer';

  @override
  String embassyOfficersProposedBy(String wallet) {
    return 'Proposed by $wallet';
  }

  @override
  String embassyOfficersTxHash(String hash) {
    return 'Tx: $hash';
  }

  @override
  String get embassyOfficersSignProposalCta => 'Review & sign';

  @override
  String get embassyOfficersCancelProposalCta => 'Cancel proposal';

  @override
  String embassyOfficersWaitingOwnerHint(String owner) {
    return 'Waiting for the bound Owner wallet ($owner) to review and sign this proposal.';
  }

  @override
  String get embassyOfficersAddDescOperator =>
      'As the Operator you propose a wallet. It waits until the Owner signs.';

  @override
  String get embassyOfficersAddDescOwner =>
      'Enter the wallet address of the new Officer. You sign with the Owner wallet in the next step.';

  @override
  String get embassyOfficersWalletLabel => 'Officer wallet address';

  @override
  String get embassyOfficersWalletHint =>
      '0x… (40 hex characters, must differ from the node Operator)';

  @override
  String get embassyOfficersErrEmpty => 'Enter an Officer wallet address.';

  @override
  String get embassyOfficersErrInvalid =>
      'Enter a valid 0x wallet address (40 hex characters, non-zero).';

  @override
  String get embassyOfficersErrMatchesOperator =>
      'The node’s Operator wallet cannot be an Officer.';

  @override
  String get embassyOfficersErrAlreadyActive =>
      'This wallet is already an active Officer.';

  @override
  String get embassyOfficersErrAlreadyPending =>
      'A pending change already exists for this wallet.';

  @override
  String get embassyOfficersProposeAddCta => 'Propose Officer';

  @override
  String get embassyOfficersSendProposalCta => 'Send proposal';

  @override
  String get embassyOfficersGrantAddCta => 'Review & sign';

  @override
  String get embassyOfficersProposedSnack =>
      'Officer change proposed — waiting for Owner signature.';

  @override
  String get embassyOfficersSubmittedSnack =>
      'Change sent to the chain, waiting for it to become final.';

  @override
  String get embassyOfficersCancelledSnack =>
      'Pending Officer proposal cancelled.';

  @override
  String get embassyOfficersRemoveProposeCta => 'Propose removal';

  @override
  String get embassyOfficersRemoveSignCta => 'Remove Officer';

  @override
  String get embassyOfficersFreezeSection => 'Emergency';

  @override
  String get embassyOfficersFreezeDesc =>
      'Disables the node permanently. The same Operator address cannot register again.';

  @override
  String get embassyOfficersFreezeActiveBanner =>
      'This node is permanently frozen. Generate a new operator key, register a new node with the Owner signature, then restore peer links and Officer permissions.';

  @override
  String get embassyOfficersFreezeOperatorNote =>
      'Only the Owner can freeze the node. Sign in with the Owner wallet to do it.';

  @override
  String get embassyOfficersFreezeCta => 'Freeze node';

  @override
  String get embassyOfficersFreezeDialogTitle => 'Emergency freeze this node?';

  @override
  String get embassyOfficersFreezeDialogWarn =>
      'This action is permanent. Nobody, including the Owner, can reactivate this address. Recovery requires a new operator key and a new node registration.';

  @override
  String get embassyOfficersFreezeStep1Title =>
      'Step 1 — Acknowledge immediate halt';

  @override
  String get embassyOfficersFreezeStep1Desc =>
      'I understand this node will immediately stop agreements, writing reports to the chain, and peer deliveries.';

  @override
  String embassyOfficersFreezeStep2Label(String keyword) {
    return 'Step 2 — Type $keyword to proceed to EIP-712 signature';
  }

  @override
  String get embassyOfficersFreezeConfirmBtn => 'Continue to Owner signature';

  @override
  String get embassyOfficersFreezeSubmittedSnack =>
      'FreezeNode submitted on chain — waiting for finalized NodeFrozen.';

  @override
  String embassyOfficersFreezePendingNote(String hash) {
    return 'Emergency freeze submitted on chain (tx $hash) — waiting for finalized NodeFrozen.';
  }

  @override
  String get loreSearchPlaceholder => 'Search every Lore channel';

  @override
  String get loreSearchChannelLabel => 'Channel';

  @override
  String get loreSearchChannelAll => 'All channels';

  @override
  String get loreChannelDocuments => 'Documents';

  @override
  String get loreChannelMemory => 'Memory';

  @override
  String get loreChannelWiki => 'Wiki';

  @override
  String get loreChannelSkills => 'Skills';

  @override
  String get loreChannelCode => 'Code';

  @override
  String get loreSearchResultsKicker => 'ALL CHANNELS';

  @override
  String loreSearchResultCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count results',
      one: '1 result',
    );
    return '$_temp0';
  }

  @override
  String loreSearchBasesSearched(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Searched $count knowledge bases',
      one: 'Searched 1 knowledge base',
      zero: 'No knowledge base searched',
    );
    return '$_temp0';
  }

  @override
  String loreSearchPartial(String channels) {
    return 'Results may be incomplete. These channels did not answer in time: $channels.';
  }

  @override
  String get loreSearchEmptyTitle => 'Nothing matched';

  @override
  String get loreSearchEmptyHint =>
      'Try other words, or widen the channel filter.';

  @override
  String get loreSearchErrorTitle => 'Search failed';

  @override
  String get loreSearchErrorHint => 'Check your connection and try again.';

  @override
  String get loreSearchClear => 'Clear search';

  @override
  String get loreSearchOpenOriginal => 'Open original';

  @override
  String loreSearchMorePassages(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '+$count more passages in this document',
      one: '+1 more passage in this document',
    );
    return '$_temp0';
  }

  @override
  String get loreEnvTest => 'Test';

  @override
  String get loreEnvStaging => 'Staging';

  @override
  String get loreEnvProduction => 'Production';

  @override
  String get loreCompareKicker => 'LORE · COMPARE';

  @override
  String get loreCompareTitle => 'Comparison';

  @override
  String get loreCompareSourcesHeading => 'Sources';

  @override
  String get loreCompareStatementsHeading => 'Statements';

  @override
  String loreCompareSummary(int agree, int conflict, int missing) {
    return '$agree agree · $conflict conflict · $missing missing';
  }

  @override
  String loreCompareOrigins(int count) {
    return '$count independent sources';
  }

  @override
  String get loreVerdictAgree => 'Agree';

  @override
  String get loreVerdictConflict => 'Conflict';

  @override
  String get loreVerdictScope => 'Different scope';

  @override
  String get loreVerdictSingle => 'One source';

  @override
  String get loreCompareMissing => 'Not stated in every source';

  @override
  String get loreCompareUnverifiedProd => 'Not verified in production';

  @override
  String get loreCompareDiffers => 'Differs by';

  @override
  String get loreCompareDiffEnvironment => 'environment';

  @override
  String get loreCompareDiffPeriod => 'period';

  @override
  String get loreCompareDiffBusiness => 'business';

  @override
  String get loreCompareNotStated => 'not stated';

  @override
  String get loreCompareEmpty => 'No comparable statements';

  @override
  String get loreCompareEmptyHint =>
      'Lore compares lines written as \"name: value\" and two-column tables.';

  @override
  String get loreCompareError => 'The comparison could not be made';

  @override
  String get loreCompareErrorHint =>
      'A source may have changed or you may no longer have access to it.';

  @override
  String get loreDraftWiki => 'Propose a Wiki change';

  @override
  String get loreDraftSkill => 'Draft a Skill';

  @override
  String get loreDraftTitleLabel => 'Title';

  @override
  String get loreDraftTargetLabel => 'Knowledge base';

  @override
  String get loreDraftCreate => 'Create draft';

  @override
  String get loreDraftCreated => 'Draft sent for review';

  @override
  String loreDraftExcluded(int count) {
    return '$count statements were left out (secret, personal data or code)';
  }

  @override
  String get loreDraftFailed => 'The draft could not be created';

  @override
  String get loreVersionsAction => 'History';

  @override
  String get loreVersionsTitle => 'Version history';

  @override
  String get loreVersionsEmpty => 'No history yet';

  @override
  String loreVersionLabel(int version) {
    return 'Version $version';
  }

  @override
  String get loreChangeCreated => 'Created';

  @override
  String get loreChangeEdited => 'Edited';

  @override
  String get loreChangeSynthesized => 'Written from documents';

  @override
  String get loreChangeApproved => 'Approved';

  @override
  String get loreChangeRejected => 'Rejected';

  @override
  String get loreChangeDrafted => 'Drafted from a comparison';

  @override
  String get loreScopeLabel => 'Boundary';

  @override
  String get loreScopePersonal => 'Personal';

  @override
  String get loreScopeProject => 'Project';

  @override
  String get loreScopeOrg => 'Organization';

  @override
  String get loreScopeFinter => 'Finter branch';

  @override
  String get loreScopeEmbassy => 'Embassy';

  @override
  String get loreScopeRefProject => 'Project number';

  @override
  String get loreScopeRefFinter => 'Branch (business:<id>/branch:<id>)';

  @override
  String get loreScopeRefEmbassy => 'Node address';

  @override
  String get loreScopeHintEmbassy =>
      'Only approved Embassy deliveries are written here.';

  @override
  String get loreCreateFailed => 'The knowledge base could not be created';

  @override
  String get loreCompareStatements => 'Compare statements';

  @override
  String get gmProjectLoreBaseLabel => 'Knowledge Base (Lore)';

  @override
  String get gmProjectToolsetsHeading => 'MCP Toolsets';

  @override
  String get gmProjectNoToolsets => 'No MCP Toolsets available';

  @override
  String get gmProjectsEmpty => 'No projects created yet';

  @override
  String get gmPlanActionPlan => 'ACTION PLAN';

  @override
  String get gmPlanOwners => 'OWNER ASSIGNMENTS';

  @override
  String get gmPlanRisks => 'IDENTIFIED RISKS';

  @override
  String get gmPlanSuccess => 'SUCCESS CRITERIA';

  @override
  String get gmPlanExplain => 'PLAN & EXPLAINABILITY';

  @override
  String commonCountInParens(int count) {
    return '($count)';
  }

  @override
  String commonHashId(int id) {
    return '#$id';
  }

  @override
  String loreBindingSettings(String mode, int priority, int topK) {
    return 'Mode: $mode · Priority: $priority · Top-K: $topK';
  }

  @override
  String loreSnapshotRow(int id, String title) {
    return '#$id · $title';
  }

  @override
  String loreSavedSourcesNumbered(int id) {
    return 'Saved comparisons · #$id';
  }

  @override
  String loreOriginRatio(int origins, int total) {
    return 'Distinct origins / selected sources · $origins / $total';
  }

  @override
  String get workspaceAccessTitle => 'Choose a workspace';

  @override
  String get workspaceAccessRetry => 'Try again';

  @override
  String get workspaceAccessUnavailable =>
      'Workspace access could not be loaded.';

  @override
  String get workspaceAccessNoProduct => 'No products assigned';

  @override
  String get workspaceAccessPersonal => 'Create personal workspace';

  @override
  String get workspaceAccessOrganization => 'Create organization';

  @override
  String get workspaceAccessName => 'Organization name';

  @override
  String get workspaceAccessInvite => 'Accept workspace invitation';

  @override
  String get workspaceAccessToken => 'Invitation code';

  @override
  String get workspaceAccessActionFailed =>
      'The workspace request could not be completed.';

  @override
  String get workspaceAccessContinue => 'Continue';

  @override
  String get workspaceAccessCancel => 'Cancel';

  @override
  String get workspaceAccessSignOut => 'Sign out';

  @override
  String get workspaceAccessSwitch => 'Switch workspace or product';

  @override
  String get workspaceAccessInitialProduct => 'Initial product';

  @override
  String get agentChatInstance => 'Agent instance';

  @override
  String get agentChatPublished => 'Published agent';

  @override
  String get agentChatCreateInstance => 'Create instance';

  @override
  String get agentChatInstanceUnavailable => 'Agent instances are unavailable.';

  @override
  String get agentChatReviewUpgrade => 'Compare published version';

  @override
  String get agentChatUpgradePromptChanged => 'Agent instructions changed.';

  @override
  String get agentChatUpgradeMetadataChanged =>
      'The published title or description changed.';

  @override
  String get agentChatUpgradeRequirementsUnknown =>
      'Tool requirements for the current version are unavailable.';

  @override
  String get agentChatUpgradeTools => 'Additional tool requirements';

  @override
  String get agentChatUpgradeLore => 'Lore bindings unavailable in the copy';

  @override
  String get agentChatKeepInstance => 'Keep current instance';

  @override
  String get agentChatTryUpgradeCopy => 'Try in a new copy';

  @override
  String get embassyAgrEyebrow => 'CONTRACTS';

  @override
  String get embassyAgrHeroTitle => 'Agreements';

  @override
  String get embassyAgrHeroSubtitle =>
      'Which report you share with each partner, and until when.';

  @override
  String get embassyAgrProposeCta => 'Propose agreement';

  @override
  String get embassyAgrStatusFulfilled => 'Fulfilled';

  @override
  String get embassyAgrLifecycleLabel => 'LIFE CYCLE';

  @override
  String get embassyAgrLifecycleRunLimit => 'run limit reached';

  @override
  String get embassyAgrLifecycleAlso =>
      'Also: Rejected · Cancelled by mutual consent · Expired';

  @override
  String embassyAgrCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count agreements',
      one: '1 agreement',
    );
    return '$_temp0';
  }

  @override
  String get embassyAgrColCounterparty => 'Counterparty';

  @override
  String get embassyAgrColReport => 'Report';

  @override
  String get embassyAgrColUsage => 'Usage';

  @override
  String get embassyAgrColEnds => 'Ends';

  @override
  String get embassyAgrNeedsDecision => 'Needs your decision';

  @override
  String embassyAgrUsageRuns(int used, int max) {
    return '$used / $max runs';
  }

  @override
  String get embassyAgrIdLabel => 'Agreement ID';

  @override
  String get embassyAgrTemplateHashLabel => 'Template hash';

  @override
  String get embassyAgrTermsHashLabel => 'Terms hash';

  @override
  String get embassyAgrSuspendedNote =>
      'On hold because the pairing with this partner was revoked. No report can run; pairing again does not reopen the agreement.';

  @override
  String get embassyAgrColConditions => 'Conditions';

  @override
  String get embassyAgrColState => 'State';

  @override
  String get embassyAgrFormatJsonSchema => 'JSON Schema';

  @override
  String get embassyAgrFormatCsv => 'CSV';

  @override
  String get embassyAgrCondLocalShort => 'Local LLM only';

  @override
  String get embassyAgrCondCloudShort => 'Cloud LLM allowed';

  @override
  String get embassyAgrCondApprovalShort => 'Human approval';

  @override
  String get embassyAgrCondNoPiiShort => 'No personal data';

  @override
  String get embassyAgrProposer => 'Proposer';

  @override
  String embassyAgrYouSuffix(String name) {
    return '$name (you)';
  }

  @override
  String get embassyAgrTxProposed => 'Proposal transaction';

  @override
  String get embassyAgrTxAccepted => 'Acceptance transaction';

  @override
  String get embassyAgrTxDecision => 'Decision transaction';

  @override
  String get embassyAgrTxCancelled => 'Cancellation transaction';

  @override
  String get embassyAgrTemplateHash => 'templateHash';

  @override
  String get embassyAgrCancelMutual => 'Cancel by mutual consent';

  @override
  String get embassyAgrReviewDecide => 'Review & decide';

  @override
  String get embassyAgrView => 'View agreement';

  @override
  String get embassyAgrPartyRequester => 'Requests the report';

  @override
  String get embassyAgrPartyProvider => 'Prepares the report';

  @override
  String get embassyAgrReportMissing =>
      'This node does not have the report content.';

  @override
  String get embassyAgrTemplateNotVerified =>
      'The report content does not match the hash in the agreement. Do not sign anything for this agreement.';

  @override
  String get embassyAgrFieldsUnknown =>
      'The template does not list its fields. See its definition under Technical details.';

  @override
  String get embassyAgrReportKicker => 'Report';

  @override
  String get embassyAgrColPreparedBy => 'Prepared by';

  @override
  String get embassyAgrColRequestedBy => 'Requested by';

  @override
  String get embassyAgrColValidity => 'Validity';

  @override
  String get embassyAgrColField => 'Field';

  @override
  String get embassyAgrColType => 'Type';

  @override
  String get embassyAgrDownloadPdf => 'Download PDF';

  @override
  String embassyAgrPdfReady(String filename) {
    return '$filename downloaded.';
  }

  @override
  String get embassyAgrPdfFailed => 'The PDF could not be prepared. Try again.';

  @override
  String get embassyPdfPageOutdated =>
      'A new version may be installed, so the PDF could not be loaded. Refresh the page and try again.';

  @override
  String get embassyPdfDate => 'Date';

  @override
  String get embassyPdfReadingCopy =>
      'This PDF is a copy for reading. The signed and verified file is the one from \"Download report\".';

  @override
  String get embassyAgrRuleNoPii => 'Contains no personal data';

  @override
  String get embassyAgrRulePii => 'May contain personal data';

  @override
  String get embassyAgrRuleLocalOnly => 'Local model only';

  @override
  String get embassyAgrRuleLocalNotRequired => 'A local model is not required';

  @override
  String get embassyAgrRuleNoCloud => 'Cloud models may not be used';

  @override
  String get embassyAgrRuleCloud => 'Cloud models may be used';

  @override
  String get embassyAgrRuleApproval => 'An officer approves every report';

  @override
  String get embassyAgrRuleNoApproval => 'No officer approval is needed';

  @override
  String embassyAgrRuleMaxBytes(String bytes) {
    return 'Largest report size: $bytes bytes';
  }

  @override
  String embassyAgrRuleForbidden(String fields) {
    return 'May not appear in the report: $fields';
  }

  @override
  String embassyAgrRuleMinGroup(String size) {
    return 'Smallest group size: $size';
  }

  @override
  String embassyAgrRuleTools(String tools) {
    return 'Tools the report needs: $tools';
  }

  @override
  String get embassyAgrFieldRequired => 'Required';

  @override
  String get embassyAgrFieldOptional => 'Optional';

  @override
  String get embassyAgrTemplateDefinition => 'Template definition';

  @override
  String get embassyFieldTypeText => 'text';

  @override
  String get embassyFieldTypeDate => 'date';

  @override
  String get embassyFieldTypeInteger => 'whole number';

  @override
  String get embassyFieldTypeNumber => 'number';

  @override
  String get embassyFieldTypeBoolean => 'yes/no';

  @override
  String get embassyFieldTypeList => 'list';

  @override
  String get embassyFieldTypeGroup => 'group';

  @override
  String embassyFieldTypeListOf(String type) {
    return 'list ($type)';
  }

  @override
  String embassyAgrReportVerified(String id) {
    return '$id verified';
  }

  @override
  String embassyAgrReportDisputed(String id) {
    return '$id disputed';
  }

  @override
  String embassyAgrReportViolations(String id) {
    return '$id violations';
  }

  @override
  String get embassyAgrHashMismatchReceipt => 'Hash mismatch on receipt';

  @override
  String get embassyAgrCopied => 'Copied to clipboard';

  @override
  String get embassyAgrOpenExplorerTooltip =>
      'Open transaction on Monad Explorer';

  @override
  String get embassyAgrCopyHashTooltip => 'Copy full hash';

  @override
  String get embassyProposeModalTitle => 'Propose a report agreement';

  @override
  String get embassyProposeStepTemplateShort => 'Template';

  @override
  String get embassyProposeTrustedPeer => 'Trusted peer';

  @override
  String get embassyProposeValidUntilLabel => 'Valid until';

  @override
  String get embassyProposeValidUntilHint => 'YYYY-MM-DD';

  @override
  String get embassyProposePickDateTooltip => 'Pick date';

  @override
  String get embassyProposeEgressTitle => 'EGRESS PROTECTION';

  @override
  String get embassyProposeLocalLlmTitle => 'Local LLM only';

  @override
  String get embassyProposeLocalLlmDesc =>
      'No cloud fallback on the provider node.';

  @override
  String get embassyProposeHumanApprovalTitle =>
      'Human approval before every delivery';

  @override
  String get embassyProposeHumanApprovalDesc =>
      'An officer signs each report with their wallet.';

  @override
  String get embassyProposeFilterPiiTitle => 'Filter personal data patterns';

  @override
  String get embassyProposeFilterPiiDesc =>
      'E-mail, phone, IBAN and national ID are rejected by the validator.';

  @override
  String get embassyProposeAdvancedToggle => 'Advanced egress limits';

  @override
  String get embassyProposeContinueTerms => 'Continue to terms';

  @override
  String get embassyProposeContinueReview => 'Continue to review';

  @override
  String get embassyProposeContinueSign => 'Continue to signing';

  @override
  String get embassyProposeHashExplain =>
      'Hashes are tamper-proof fingerprints: templateHash locks the report structure and termsHash locks your dates, run limit, and egress rules so neither node can alter them silently.';

  @override
  String get embassyProposeValidDateError =>
      'Enter a future date as YYYY-MM-DD and a positive run limit.';

  @override
  String get embassyProposeCloseTooltip => 'Close';

  @override
  String get embassyReviewTitle => 'Review incoming agreement';

  @override
  String get embassyReviewProposedBy => 'Proposed by';

  @override
  String get embassyReviewProposedOn => 'Proposed on';

  @override
  String get embassyReviewTemplateCard => 'Template';

  @override
  String get embassyReviewTemplateMismatch =>
      'The template hash could not be verified.';

  @override
  String get embassyReviewEgressPolicy => 'Egress policy';

  @override
  String get embassyReviewTxPendingOnMonad => 'Proposal tx pending';

  @override
  String get embassyReviewHashMismatchLock =>
      'TERMS_MISMATCH detected — decision buttons are locked to protect your node.';

  @override
  String get embassyReviewRejectLabel => 'Rejection reason (optional)';

  @override
  String get embassyReviewRejectHint =>
      'Explain which terms are not acceptable';

  @override
  String get embassyReviewSignAccept => 'Sign and accept';

  @override
  String get embassyReviewCancelStep => 'Cancel';

  @override
  String get embassyReviewSendChange => 'Send change request';

  @override
  String get embassyNodeSideRequester => 'Requester';

  @override
  String get embassyNodeSideProvider => 'Provider';

  @override
  String get embassyNodeSideBoth => 'Requester and provider';

  @override
  String get embassyAppDecisionLede =>
      'Approving signs this report; the node then writes its hash on chain and sends it.';

  @override
  String embassyAppDecisionLedeTo(String organisation) {
    return 'Approving signs this report; the node then writes its hash on chain and sends it to $organisation.';
  }

  @override
  String get embassyTechnicalDetails => 'Technical details';

  @override
  String get embassyAppRawContent => 'Raw content';

  @override
  String get embassyAppReportSection => 'Report';

  @override
  String get embassyAppRecipient => 'Recipient';

  @override
  String embassySignStatement(String what) {
    return 'You are signing: $what';
  }

  @override
  String get embassyPathRunning => 'Agent is working';

  @override
  String get embassyPathRan => 'Ran';

  @override
  String get embassyPathChecked => 'Checked';

  @override
  String get embassyPathApproved => 'Approved';

  @override
  String get embassyPathOnChain => 'On chain';

  @override
  String get embassyPathDelivered => 'Reached the recipient';

  @override
  String get embassyPathWaitingOfficer => 'Waiting for the Officer’s decision.';

  @override
  String get embassyPathGoToApproval => 'Go to approval';

  @override
  String get embassyAuditSearch => 'Search entries';

  @override
  String get embassyAuditSearchHint => 'Search event, wallet, ID or hash';

  @override
  String get embassyAuditAllEvents => 'All events';

  @override
  String get embassyAuditActorHint => 'Wallet address';

  @override
  String get embassyAuditDate => 'Date';

  @override
  String get embassyAuditAllTime => 'All time';

  @override
  String get embassyAuditToday => 'Today';

  @override
  String embassyAuditLastDays(int days) {
    return 'Last $days days';
  }

  @override
  String get embassyAuditCustomRange => 'Custom range';

  @override
  String embassyAuditFiltersCount(int count) {
    return 'Filters ($count)';
  }

  @override
  String embassyAuditNoMatch(String query) {
    return 'No entries found for “$query”';
  }

  @override
  String get embassyAuditNoMatchInside =>
      'The search only looks inside the selected filters.';

  @override
  String get embassyAuditNoMatchHint => 'Try another search or filter.';

  @override
  String get embassyAuditTime => 'Time';

  @override
  String get embassyAuditNumber => 'No.';

  @override
  String get embassyAuditFilterByActor => 'Filter by this actor';

  @override
  String get embassyAuditExportNote =>
      'Exports the entries that match the filters.';

  @override
  String get embassyAuditNotVerified =>
      'Hash chain enabled. Not verified in this session.';

  @override
  String embassyAuditLastCheck(String time, String result) {
    return 'Last check: $time, $result';
  }

  @override
  String embassyAuditShortOk(int count) {
    return '$count entries, intact';
  }

  @override
  String embassyAuditShortPartial(int count) {
    return '$count entries, partly verified';
  }

  @override
  String embassyAuditShortBroken(int idx) {
    return 'entry #$idx is broken';
  }

  @override
  String get embassyAuditShortMismatch => 'the log differs from the chain';

  @override
  String get embassyAuditOpenReport => 'Open report';

  @override
  String get embassyAuditReportTitle => 'Integrity report';

  @override
  String get embassyAuditReportOk => 'Verified';

  @override
  String get embassyAuditReportOkLead =>
      'The entries have not been changed since they were written.';

  @override
  String get embassyAuditReportPartial => 'Partly verified';

  @override
  String get embassyAuditReportPartialLead =>
      'The local entries are consistent, but the comparison with the chain could not be completed.';

  @override
  String get embassyAuditReportBroken => 'Tampering found';

  @override
  String embassyAuditReportBrokenLead(int idx) {
    return 'The chain breaks at entry #$idx. The entry may have been changed after it was written.';
  }

  @override
  String get embassyAuditReportMismatch => 'Mismatch found';

  @override
  String get embassyAuditReportMismatchLead =>
      'The local entries are consistent with each other but differ from the chain.';

  @override
  String get embassyAuditReportNode => 'Node';

  @override
  String get embassyAuditReportBy => 'Verified by';

  @override
  String get embassyAuditReportChecked => 'Entries checked';

  @override
  String get embassyAuditReportResult => 'Result';

  @override
  String get embassyAuditReportUnsigned =>
      'This report is not signed. Export the entries for signed evidence.';

  @override
  String get embassyAuditCheckSound => 'Intact';

  @override
  String embassyAuditCheckSoundText(int count) {
    return 'Each of the $count entries links to the one before it.';
  }

  @override
  String embassyAuditCheckBreaks(int idx) {
    return 'Breaks at #$idx';
  }

  @override
  String embassyAuditCheckSoundBefore(int count) {
    return 'The $count entries before it are intact.';
  }

  @override
  String get embassyAuditCheckAnchor => 'On-chain record';

  @override
  String get embassyAuditCheckEvents => 'On-chain events';

  @override
  String get embassyAuditCheckMatches => 'Matches';

  @override
  String get embassyAuditCheckDiffers => 'Differs';

  @override
  String get embassyAuditCheckNotDone => 'Not compared';

  @override
  String get embassyAuditCheckNoChain =>
      'This node is not connected to a chain.';

  @override
  String get embassyAuditCheckEventsMatch =>
      'All finalised events match the log.';

  @override
  String get embassyAuditCheckEventsDiffer =>
      'Some finalised events do not match the log.';

  @override
  String get embassyAuditCheckEventsOpen =>
      'The finalised events could not be compared yet.';

  @override
  String get embassyAuditGoBroken => 'Go to the broken entry';

  @override
  String embassyAuditBrokenMissing(int idx) {
    return 'Entry #$idx is missing from the log.';
  }

  @override
  String embassyAuditPrevOwnHash(int idx) {
    return 'Hash of entry #$idx';
  }

  @override
  String embassyAuditPrevExpected(int idx) {
    return 'Previous hash written in entry #$idx';
  }

  @override
  String get embassyAuditLinkBroken =>
      'These two must be equal. The chain breaks here.';

  @override
  String get embassyAuditLinkHolds =>
      'The link to the previous entry holds. This entry’s content no longer matches its own hash or its on-chain record.';

  @override
  String get embassyPathCheckedNext => 'Checks';

  @override
  String get embassyPathApprovedNext => 'Approval';

  @override
  String get embassyPathOnChainNext => 'Chain record';

  @override
  String get embassyPathDeliveredNext => 'Delivery';

  @override
  String get embassyRunLiveEmpty => 'Steps appear here as the agent works.';

  @override
  String get embassyNotificationsAReportAwaitsYourApproval =>
      'A report awaits your approval';

  @override
  String get embassyNotificationsReportStillWaiting =>
      'A report is still waiting for your approval';

  @override
  String get embassyNotificationsOpenItToSign => 'Open it to sign.';

  @override
  String get embassyNotificationsDeliveryStopped => 'Delivery stopped';

  @override
  String get embassyNotificationsHashMismatch =>
      'The report no longer matches its approved hash.';

  @override
  String get embassyNotificationsNotDelivered => 'Not delivered';

  @override
  String get embassyNotificationsPeerUnavailable =>
      'The peer node could not be reached. It can be retried.';

  @override
  String get embassyNotificationsReceivedReportDisputed =>
      'Received report disputed';

  @override
  String get embassyNotificationsTheContentDoesNotMatchTheHashOnChain =>
      'The content does not match the hash on chain.';

  @override
  String get embassyNotificationsReceivedReportHasViolations =>
      'Received report has violations';

  @override
  String get embassyNotificationsSomeFieldsBreakTheSchema =>
      'Some fields break the schema.';

  @override
  String get embassyNotificationsNewReportVerified => 'New report verified';

  @override
  String get embassyNotificationsNewReportReceived => 'New report received';

  @override
  String get embassyNotificationsAJobAwaitsYourApproval =>
      'A job awaits your approval';

  @override
  String get embassyNotificationsRemoteJobCompleted => 'Remote job completed';

  @override
  String get embassyNotificationsRemoteJobRejected => 'Remote job rejected';

  @override
  String get embassyNotificationsRemoteJobExpired => 'Remote job expired';

  @override
  String get embassyNotificationsJobFailed => 'Job failed';

  @override
  String get embassyNotificationsNewAgreementProposal =>
      'New agreement proposal';

  @override
  String get embassyNotificationsAgreementIsActive => 'Agreement is active';

  @override
  String get embassyNotificationsAgreementTermsDoNotMatch =>
      'Agreement terms do not match';

  @override
  String get embassyNotificationsAgreementChangeRequested =>
      'Agreement change requested';

  @override
  String get embassyNotificationsAgreementCancellationRequested =>
      'Agreement cancellation requested';

  @override
  String get embassyNotificationsAgreementUpdated => 'Agreement updated';

  @override
  String get embassyNotificationsNewPairingRequest => 'New pairing request';

  @override
  String get embassyNotificationsPairingComplete => 'Pairing complete';

  @override
  String get embassyNotificationsPairingRejected => 'Pairing rejected';

  @override
  String get embassyNotificationsPairingRemoved => 'Pairing removed';

  @override
  String get embassyNotificationsPairingRequestExpired =>
      'Pairing request expired';

  @override
  String get embassyNotificationsPairingUpdated => 'Pairing updated';

  @override
  String get embassyNotificationsNewToolLinkProposal =>
      'New tool link proposal';

  @override
  String get embassyNotificationsCounterOfferOnAToolLink =>
      'Counter-offer on a tool link';

  @override
  String get embassyNotificationsToolLinkIsActive => 'Tool link is active';

  @override
  String get embassyNotificationsToolLinkRejected => 'Tool link rejected';

  @override
  String get embassyNotificationsToolLinkRemoved => 'Tool link removed';

  @override
  String get embassyNotificationsToolLinkUpdated => 'Tool link updated';

  @override
  String get embassyNotificationsNodeHealthProblem => 'Node health problem';

  @override
  String get embassyNotificationsTheModelIsNotResponding =>
      'The model is not responding.';

  @override
  String get embassyNotificationsTheChainRPCHasAProblem =>
      'The chain RPC has a problem.';

  @override
  String get embassyNotificationsTheAuditLogFailedItsIntegrityCheck =>
      'The audit log failed its integrity check.';

  @override
  String get embassyNotificationsTheDatabaseIsDown => 'The database is down.';

  @override
  String get embassyNotificationsPeerNodesCannotBeReached =>
      'Peer nodes cannot be reached.';

  @override
  String get embassyNotificationsChainTransactionsAreNotBeingSent =>
      'Chain transactions are not being sent.';

  @override
  String get embassyNotificationsChainEventsAreLaggingBehind =>
      'Chain events are lagging behind.';

  @override
  String get embassyAgreementsPartnersHelp =>
      'Paired partner nodes and the Registry directory.';

  @override
  String get embassyAgreementsReportTemplates => 'Report templates';

  @override
  String get embassyAgreementsTemplatesHelp =>
      'Create, validate, and manage the JSON Schema and CSV templates used in report agreements.';

  @override
  String get embassyApprovalsApprovals => 'Approvals';

  @override
  String get embassyApprovalsPending => 'Pending';

  @override
  String get embassyApprovalsApproved => 'Approved';

  @override
  String get embassyApprovalsRejected => 'Rejected';

  @override
  String get embassyDashboardActiveAgreements => 'Active agreements';

  @override
  String get embassyDashboardDelivered => 'Delivered';

  @override
  String get embassyDashboardReceived => 'Received';

  @override
  String get embassyDashboardActiveOnChain => 'Active on chain';

  @override
  String get embassyDashboardInCatalogue => 'In catalogue';

  @override
  String get embassyDashboardSentToPeers => 'Sent to peers';

  @override
  String get embassyDashboardVerifiedReports => 'Verified reports';

  @override
  String get embassyDashboardNeedsReview => 'Needs review';

  @override
  String get embassyDashboardAllClear => 'All clear';

  @override
  String get embassyDeliveryVerified => 'Verified';

  @override
  String get embassyDeliveryDisputes => 'Disputes';

  @override
  String get embassyDeliveryRetries => 'Retries';

  @override
  String get embassyDeliverySubtitle =>
      'Inbound and outbound report deliveries with peer nodes.';

  @override
  String get embassyDeliveryInbox => 'Inbox';

  @override
  String get embassyDeliveryOutbox => 'Outbox';

  @override
  String get embassyDeliverySearchLocalLore => 'Search local Lore';

  @override
  String get embassyDeliverySearchListedDeliveries =>
      'Search listed deliveries';

  @override
  String get embassyDeliveryBackToList => 'Back to list';

  @override
  String get embassyDeliveryBackToOutbox => 'Back to outbox';

  @override
  String get embassyDungeonMasterUnavailable =>
      'This node has no AI model. You can read past conversations, but not send new messages.';

  @override
  String embassyDungeonMasterMessageTooLong(Object messageMax) {
    return 'A message can have at most $messageMax characters.';
  }

  @override
  String get embassyDungeonMasterRegenerate =>
      'Suggest a different team and plan for the same goal.';

  @override
  String get embassyDungeonMasterRequestWeekly =>
      'Plan how to get a weekly stock report from our partner';

  @override
  String get embassyDungeonMasterPropose =>
      'Build a team to prepare a new agreement proposal';

  @override
  String get embassyDungeonMasterBuildATeamToCheckTheReportsWeReceive =>
      'Build a team to check the reports we receive';

  @override
  String get embassyDungeonMasterMakeAFollowUpPlanForLateDeliveries =>
      'Make a follow-up plan for late deliveries';

  @override
  String get embassyDungeonMasterProvideWeekly =>
      'Plan how to provide our partner a weekly stock report';

  @override
  String get embassyDungeonMasterReview =>
      'Build a team to review reports before approval';

  @override
  String get embassyDungeonMasterAssess =>
      'Build a team to assess incoming agreement proposals';

  @override
  String get embassyDungeonMasterBuildATeamToDecideWhichDataWeShare =>
      'Build a team to decide which data we share';

  @override
  String get embassyDungeonMasterMakeAPlanForChoosingOurFirstPartner =>
      'Make a plan for choosing our first partner';

  @override
  String get embassyDungeonMasterDesign =>
      'Build a team to design our first report template';

  @override
  String get embassyDungeonMasterPlanAnApprovalProcessForReports =>
      'Plan an approval process for reports';

  @override
  String get embassyDungeonMasterBuildATeamToGetUsReadyForAnAudit =>
      'Build a team to get us ready for an audit';

  @override
  String get embassyDungeonMasterThisNodeHasNoModel => 'This node has no model';

  @override
  String get embassyDungeonMasterIntro =>
      'Prepare a team and a plan for the reports, agreements and approvals you run with your partners.';

  @override
  String get embassyDungeonMasterYouDecide => 'You decide.';

  @override
  String get embassyDungeonMasterWaiting =>
      'The node\'s own model is answering. This can take over a minute.';

  @override
  String get embassyInboundDetailRemoveFromLore => 'Remove from Lore';

  @override
  String get embassyInboundDetailAddToLore => 'Add to Lore';

  @override
  String get embassyLoginVaultLocked =>
      'The node restarted with its vault locked. Open it with the vault passphrase before signing in.';

  @override
  String get embassyLoginVaultPassphrase => 'Vault passphrase';

  @override
  String get embassyLoginUnlockVault => 'Unlock vault';

  @override
  String get embassyLoreSearchChunksOfIndexedReports =>
      'Search chunks of indexed reports';

  @override
  String get embassyLoreClearSearch => 'Clear search';

  @override
  String get embassyLoreIndexed => 'Indexed';

  @override
  String get embassyLoreNotIndexed => 'Not indexed';

  @override
  String get embassyLoreNoReportsInTheIndex => 'No reports in the index.';

  @override
  String get embassyLoreNoVerifiedReportsLeftToIndex =>
      'No verified reports left to index.';

  @override
  String get embassyLoreIndexAReportFromTheNotIndexedTab =>
      'Index a report from the \"Not indexed\" tab.';

  @override
  String embassyLoreSearchSummary(num chunks, num reportCount) {
    String _temp0 = intl.Intl.pluralLogic(
      chunks,
      locale: localeName,
      other: '$chunks chunks',
      one: '1 chunk',
    );
    String _temp1 = intl.Intl.pluralLogic(
      reportCount,
      locale: localeName,
      other: '$reportCount reports',
      one: '1 report',
    );
    return '$_temp0 · $_temp1';
  }

  @override
  String get embassyRemoteJobLinkRuleAuto => 'Link rule (auto)';

  @override
  String get embassyRemoteJobSent => 'Sent';

  @override
  String get embassyRemoteJobAwaitingPeerApproval => 'Awaiting peer approval';

  @override
  String get embassyRemoteJobEnded => 'Ended';

  @override
  String get embassyRemoteJobPayload => 'Payload';

  @override
  String embassyRemoteJobBytesBytes(num bytes) {
    String _temp0 = intl.Intl.pluralLogic(
      bytes,
      locale: localeName,
      other: '$bytes bytes',
      one: '1 byte',
    );
    return '$_temp0';
  }

  @override
  String get embassyRemoteJobDataDeleted => 'Data deleted';

  @override
  String get embassyRunsRemoveAssignment => 'Remove assignment';

  @override
  String get embassyRunsDisableWarning =>
      'It will not run again. Its history and audit entries stay.';

  @override
  String get embassyRunsRemove => 'Remove';

  @override
  String get embassyRunsNoAssignmentsYet => 'No assignments yet';

  @override
  String get embassyRunsAssignmentHelp =>
      'An assignment is an agent that produces an agreement’s report on time. Start by choosing an active agreement.';

  @override
  String get embassyRunsShowAllHistory => 'Show all history';

  @override
  String get embassyRunsRemoteJobsSentToPeerNodesTools =>
      'Remote jobs sent to peer nodes’ tools.';

  @override
  String get embassyRunsSubtitle =>
      'Assignments that produce reports for your partners, and their runs.';

  @override
  String get embassyRunsNewAssignmentFromAgreement =>
      'New assignment from agreement';

  @override
  String get embassyRunsAssignments => 'Assignments';

  @override
  String get embassyRunsHistory => 'History';

  @override
  String get embassyRunDetailReportPath => 'Report path';

  @override
  String get embassyRunDetailDryRunReport => 'Dry-run report';

  @override
  String get embassyRunDetailRepaired =>
      'The model corrected its first answer once; the report passes the rules.';

  @override
  String get embassyRunDetailOnlyAnOfficerCanSeeTheReportContent =>
      'Only an Officer can see the report content.';

  @override
  String get embassyRunDetailReportID => 'Report ID';

  @override
  String get embassyRunDetailAssignment => 'Assignment';

  @override
  String get embassyTerminalRetryDelivery => 'Retry delivery';

  @override
  String get embassyTerminalRunAssignment => 'Run assignment';

  @override
  String get embassyTerminalNoFailedDeliveriesToRetry =>
      'No failed deliveries to retry.';

  @override
  String get embassyTerminalNoActiveAssignmentsToRun =>
      'No active assignments to run.';

  @override
  String get embassyTerminalVerifyAuditChain => 'Verify audit chain';

  @override
  String embassyTerminalSummary(num nodeCount, num edgeCount) {
    String _temp0 = intl.Intl.pluralLogic(
      nodeCount,
      locale: localeName,
      other: '$nodeCount nodes',
      one: '1 node',
    );
    String _temp1 = intl.Intl.pluralLogic(
      edgeCount,
      locale: localeName,
      other: '$edgeCount links',
      one: '1 link',
    );
    return '$_temp0 · $_temp1 · Actions apply to the selected node.';
  }

  @override
  String embassyTerminalNodesSummary(num nodeCount) {
    String _temp0 = intl.Intl.pluralLogic(
      nodeCount,
      locale: localeName,
      other: '$nodeCount nodes',
      one: '1 node',
    );
    return '$_temp0 · Actions apply to the selected node only.';
  }

  @override
  String get embassyTerminalMultiNodeMap => 'Multi-node map';

  @override
  String get embassyTerminalAutoLayout => 'Auto-layout';

  @override
  String get embassyTerminalAddNode => 'Add node';

  @override
  String get embassyTerminalMap => 'Map';

  @override
  String get embassyTerminalNodes => 'Nodes';

  @override
  String get embassyTerminalInspector => 'Inspector';

  @override
  String get embassyTerminalShowNodeList => 'Show node list';

  @override
  String get embassyTerminalShowInspector => 'Show inspector';

  @override
  String get embassyToolsLinks => 'Links';

  @override
  String get embassyToolsTheCatalogueIsReadOnlyAnOperatorMakesChanges =>
      'The catalogue is read-only; an Operator makes changes.';

  @override
  String get embassyAuditListPeerStatusChanged => 'Peer status changed';

  @override
  String get embassyAuditListToolLinkChanged => 'Tool link changed';

  @override
  String get embassyChatNoChanges =>
      'No changes made. Specify the action and target or choose from All actions.';

  @override
  String get embassyChatResultsBelow => 'Results below.';

  @override
  String get embassyChatReviewTheProposedActions =>
      'Review the proposed actions.';

  @override
  String get embassyChatStoppedRemainingStepsWereNotStarted =>
      'Stopped. Remaining steps were not started.';

  @override
  String get embassyChatAllActions => 'All actions';

  @override
  String get embassyChatAddStep => 'Add step';

  @override
  String get embassyChatDungeonMasterIsTyping => 'Dungeon Master is typing';

  @override
  String get embassyChatWhatWouldYouLikeToDoOnThisNode =>
      'What would you like to do on this node?';

  @override
  String get embassyChatShowNodeHealth => 'Show node health';

  @override
  String get embassyChatListPendingJobs => 'List pending jobs';

  @override
  String get embassyChatShowReportsAwaitingApproval =>
      'Show reports awaiting approval';

  @override
  String get embassyChatSummarizeRecentAuditEntries =>
      'Summarize recent audit entries';

  @override
  String get embassyChatNeverSharePasswordsKeysOrSignatures =>
      'Never share passwords, keys or signatures.';

  @override
  String get embassyChatAwaitingYourApproval => 'Awaiting your approval';

  @override
  String get embassyChatRemove => 'Remove';

  @override
  String get embassyChatConfirmAndApply => 'Confirm and apply';

  @override
  String get embassyChatProposalCancelled => 'Proposal cancelled.';

  @override
  String get embassyChatActionsAwaitingConfirmation => 'Awaiting confirmation';

  @override
  String get embassyChatActionsSendDirectlyToNode => 'Send directly to node';

  @override
  String get embassyChatEditorChooseAnAction => 'Choose an action';

  @override
  String get embassyChatEditorRequiresReview => 'Requires review';

  @override
  String get embassyChatEditorQueries => 'Queries';

  @override
  String get embassyChatEditorInteger => 'Integer';

  @override
  String get embassyChatEditorCommaSeparated => 'Comma separated';

  @override
  String get embassyChatEditorRequiredHint =>
      'Starred fields are required. Do not enter secrets.';

  @override
  String get embassyChatEditorCheckThisValue => 'Check this value';

  @override
  String get embassyChatEditorReview => 'Review';

  @override
  String get embassyChatEditorQuery => 'Query';

  @override
  String embassyChatResultCountItems(num count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count items',
      one: '1 item',
    );
    return '$_temp0';
  }

  @override
  String embassyChatResultAndNMore(Object n) {
    return 'and $n more';
  }

  @override
  String get embassyChatResultNothingFound => 'Nothing found.';

  @override
  String get embassyDeliveryPathIssue => 'Issue';

  @override
  String embassyDeliveryPathToPeer(Object peer) {
    return 'To $peer';
  }

  @override
  String get embassyDeliveryPathMessageQueued => 'Message queued';

  @override
  String get embassyDeliveryPathReportPrepared => 'Report prepared';

  @override
  String get embassyDeliveryPathHashWrittenOnChain => 'Hash written on chain';

  @override
  String get embassyDeliveryPathReceivedByThePeerNode =>
      'Received by the peer node';

  @override
  String embassyDeliveryNoRetry(String attempts) {
    return '$attempts attempts made. It will not retry on its own.';
  }

  @override
  String embassyDeliveryAttemptCount(String attempts) {
    return '$attempts attempts';
  }

  @override
  String get embassyDeliveryPathAttempts => 'Attempts';

  @override
  String get embassyDeliveryPathLastActivity => 'Last activity';

  @override
  String get embassyDeliveryPathEnvelopeID => 'Envelope ID';

  @override
  String get embassyDeliveryPathHashRecord => 'Hash record';

  @override
  String get embassyDeliveryPathHashComparedWithTheChain =>
      'Hash compared with the chain';

  @override
  String get embassyDeliveryPathSchemaChecked => 'Schema checked';

  @override
  String get embassyDeliveryPathReceiptWrittenOnChain =>
      'Receipt written on chain';

  @override
  String get embassyDeliveryPathAwaitingADecision => 'Awaiting a decision';

  @override
  String get embassyDeliveryPathAnOfficerCanDisputeIt =>
      'An Officer can dispute it';

  @override
  String get embassyDeliveryPathWrongType => 'Wrong type';

  @override
  String get embassyDeliveryPathRequiredFieldMissing =>
      'Required field missing';

  @override
  String get embassyDeliveryPathNotAnAllowedValue => 'Not an allowed value';

  @override
  String get embassyDeliveryMessageAgreementTerms => 'Agreement proposal';

  @override
  String get embassyDeliveryMessageChangeRequest => 'Change request';

  @override
  String get embassyDeliveryMessageTermsMismatch => 'Terms mismatch';

  @override
  String get embassyDeliveryMessagePairRequest => 'Pairing request';

  @override
  String get embassyDeliveryMessagePairAccept => 'Pairing accepted';

  @override
  String get embassyDeliveryMessagePairReject => 'Pairing rejected';

  @override
  String get embassyDeliveryMessagePairRevoke => 'Pairing revoked';

  @override
  String embassyDeliveryDownloaded(String filename) {
    return 'Downloaded $filename.';
  }

  @override
  String embassyDeliveryPeerMessageNumber(Object number) {
    return 'Peer message #$number';
  }

  @override
  String embassyDeliveryReportShort(Object short) {
    return 'Report $short';
  }

  @override
  String get embassyFeedbackCopyDetails => 'Copy details';

  @override
  String get embassyFeedbackYourWalletIsOnMonadTestnet =>
      'Your wallet is on Monad Testnet.';

  @override
  String get embassyFeedbackSwitchNetworkFailed =>
      'Could not switch to Monad Testnet. Open your wallet and approve the request.';

  @override
  String embassyIdentityListHideLabel(Object label) {
    return 'Hide $label';
  }

  @override
  String embassyIdentityListShowLabel(Object label) {
    return 'Show $label';
  }

  @override
  String embassyJobsBoardCountViolations(num count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count violations',
      one: '1 violation',
    );
    return '$_temp0';
  }

  @override
  String get embassyJobsBoardAutoByLink => 'Auto by link';

  @override
  String get embassyJobsBoardDataDeleted => 'data deleted';

  @override
  String get embassyJobsBoardKind => 'Kind';

  @override
  String get embassyJobsBoardRunning => 'Running';

  @override
  String get embassyJobsBoardAwaitingApproval => 'Awaiting approval';

  @override
  String get embassyJobsBoardDone => 'Done';

  @override
  String embassyJobsBoardRecordTotal(num count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count records',
      one: '1 record',
    );
    return '$_temp0';
  }

  @override
  String get embassyJobsBoardNoJobsYet => 'No jobs yet.';

  @override
  String get embassyJobsBoardAnAssignmentShowsUpHereWhenItRuns =>
      'An assignment shows up here when it runs.';

  @override
  String get embassyJobsBoardUseSendRemoteJobToCallAPeerSTool =>
      'Use “Send remote job” to call a peer’s tool.';

  @override
  String get embassyJobsBoardJob => 'Job';

  @override
  String get embassyJobsBoardPartner => 'Partner';

  @override
  String get embassyLinkTermsExpires => 'Expires';

  @override
  String get embassyLinkTermsQuotaAndExpiry => 'Quota and expiry';

  @override
  String get embassyLinkTermsMaximumAcceptedJobsInARollingHour =>
      'Maximum accepted jobs in a rolling hour';

  @override
  String get embassyLinkTermsChooseExpiryDateAndTime =>
      'Choose expiry date and time';

  @override
  String get embassyLinkTermsEnterAPositiveQuotaAndAFutureDate =>
      'Enter a positive quota and a future date.';

  @override
  String embassyLoreChunkChunkNo(Object chunkNo) {
    return 'Chunk #$chunkNo';
  }

  @override
  String get embassyLoreShowReport => 'Show report';

  @override
  String get embassyLoreSender => 'Sender';

  @override
  String get embassyLoreOpenInDelivery => 'Open in Delivery';

  @override
  String get embassyOfficersPanelOfficers => 'Officers';

  @override
  String get embassyPartnerDialogsThisNodeIsUnavailableForPairing =>
      'This node is unavailable for pairing.';

  @override
  String get embassyPartnerKeyUnavailable =>
      'Directory key unavailable. Verify the wallet address with the peer.';

  @override
  String get embassyPartnerDialogsEncryptionKeyFromTheMonadDirectory =>
      'Encryption key from the Monad directory';

  @override
  String get embassyPartnerVerifiedKey =>
      'I verified the key fingerprint with the peer over a separate channel.';

  @override
  String get embassyPartnerEndpointHint =>
      'The peer\'s federation endpoint; ask the peer for it.';

  @override
  String embassyPartnerVersionsHint(num count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count versions',
      one: '1 version',
    );
    return '$_temp0 · Select a version to inspect and compare.';
  }

  @override
  String get embassyPartnerLatest => 'Latest';

  @override
  String get embassyPartnerVersions => 'Versions';

  @override
  String get embassyPartnerOlderVersion => 'Older version';

  @override
  String get embassyPartnerCompareWith => 'Compare with';

  @override
  String get embassyPartnerNoComparisonThisVersionOnly =>
      'No comparison (this version only)';

  @override
  String get embassyPartnerLatestDetail => ' (Latest)';

  @override
  String get embassyPartnerFIELD => 'FIELD';

  @override
  String get embassyPartnerSelected => '(Selected)';

  @override
  String get embassyPartnerCompare => '(Compare)';

  @override
  String get embassyPartnerCreated => 'Created';

  @override
  String get embassyPartnerFIELDCHANGES => 'FIELD CHANGES';

  @override
  String get embassyPartnerNoFieldOrColumnDifferences =>
      'No field or column differences.';

  @override
  String get embassyPartnerValidateExampleAndPreviewHash =>
      'Validate example and preview hash';

  @override
  String embassyReportTableShowMoreRowsShownTotal(Object shown, Object total) {
    return 'Show more rows ($shown/$total)';
  }

  @override
  String get embassyRunnerManual => 'Manual';

  @override
  String get embassyRunnerPassed => 'Passed';

  @override
  String get embassyRunnerDidNotPass => 'Did not pass';

  @override
  String get embassyRunnerDryRunFailed => 'Dry run failed';

  @override
  String get embassyRunnerDryRunNeeded => 'Dry run needed';

  @override
  String get embassyRunnerDryRunInProgress => 'Dry run in progress';

  @override
  String get embassyRunnerReady => 'Ready';

  @override
  String get embassyRunnerOff => 'Off';

  @override
  String embassyRunnerCountAssignments(num count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count assignments',
      one: '1 assignment',
    );
    return '$_temp0';
  }

  @override
  String get embassyRunnerLastRun => 'Last run';

  @override
  String get embassyRunnerLast => 'Last:';

  @override
  String get embassyRunnerTheLastDryRunSPageSaysWhy =>
      'The last dry run’s page says why.';

  @override
  String get embassyRunnerDryRunHelp =>
      'A dry run has to pass first. Its report is not sent to anyone.';

  @override
  String get embassyRunnerTheAssignmentCanRunOnceItPasses =>
      'The assignment can run once it passes.';

  @override
  String get embassyRunnerTheReportGoesToTheOfficerWhenItEnds =>
      'The report goes to the Officer when it ends.';

  @override
  String get embassyRunnerARunSendsItsReportToTheOfficerForApproval =>
      'A run sends its report to the Officer for approval.';

  @override
  String get embassyRunnerTurnedOffOnThePlatformTurnItOnThere =>
      'Turned off on the platform; turn it on there.';

  @override
  String get embassyRunnerTryAgain => 'Try again';

  @override
  String get embassyRunnerStartDryRun => 'Start dry run';

  @override
  String get embassyRunnerWatch => 'Watch';

  @override
  String get embassyRunnerRunDetails => 'Details';

  @override
  String get embassyRunnerToolsAllowed => 'Tools allowed';

  @override
  String get embassyRunnerNoTools => 'No tools';

  @override
  String embassyRunnerTurnCount(num turns) {
    String _temp0 = intl.Intl.pluralLogic(
      turns,
      locale: localeName,
      other: '$turns turns',
      one: '1 turn',
    );
    return '$_temp0';
  }

  @override
  String get embassyRunnerPromptVersion => 'Prompt version';

  @override
  String get embassyRunnerSource => 'Source';

  @override
  String get embassyRunnerBoundOnThisNode => 'Bound on this node';

  @override
  String get embassyRunnerSyncedFromPlatform => 'Synced from platform';

  @override
  String get embassyRunnerTheAgentSPrompt => 'The agent’s prompt';

  @override
  String get embassyRunnerNextRun => 'Next run';

  @override
  String get embassyRunnerLastRuns => 'Last runs';

  @override
  String get embassyRunnerItHasNotRunYet => 'It has not run yet.';

  @override
  String get embassyRunnerDryRunAgain => 'Dry run again';

  @override
  String get embassyRunTheModelDidNotFitInMemoryAndCouldNotLoad =>
      'The model did not fit in memory and could not load.';

  @override
  String get embassyRunNotAllowed => 'Not allowed';

  @override
  String get embassyRunUnknownTool => 'Unknown tool';

  @override
  String get embassyRunInvalidArguments => 'Invalid arguments';

  @override
  String get embassyRunTimedOut => 'Timed out';

  @override
  String get embassyRunAddressBlocked => 'Address blocked';

  @override
  String get embassyRunToolDidNotAnswer => 'Tool did not answer';

  @override
  String get embassyShellMultiNode => 'Multi-node';

  @override
  String get embassyShellReporting => 'Reporting';

  @override
  String get embassyShellWorkspace => 'Workspace';

  @override
  String get embassyShellNetworkSecurity => 'Network & security';

  @override
  String get embassyToolLinksCheckToolsQuota => 'Check tools & quota';

  @override
  String get embassyToolLinksConditionsUnknown =>
      'Could not verify support for conditions. Only a tool list can be sent.';

  @override
  String get embassyToolLinksWeCall => 'We call';

  @override
  String get embassyToolLinksOpenToThem => 'Open to them';

  @override
  String get embassyToolLinksHelp =>
      'On-chain tool links with peers: which of our tools they may call and which of theirs we call.';

  @override
  String get embassyToolLinksPeer => 'Peer';

  @override
  String get embassyToolLinksDirection => 'Direction';

  @override
  String get embassyToolEndpoint => 'Endpoint';

  @override
  String get embassyToolAllowed => 'Allowed';

  @override
  String get embassyToolBlocked => 'Blocked';

  @override
  String embassyTopologyCanvasActiveAgreementCountAgreements(
      num activeAgreementCount) {
    String _temp0 = intl.Intl.pluralLogic(
      activeAgreementCount,
      locale: localeName,
      other: '$activeAgreementCount agreements',
      one: '1 agreement',
    );
    return '$_temp0';
  }

  @override
  String get embassyTopologyCanvasProposalPending => 'Proposal pending';

  @override
  String embassyTopologyCanvasActiveLinkCountLinks(num activeLinkCount) {
    String _temp0 = intl.Intl.pluralLogic(
      activeLinkCount,
      locale: localeName,
      other: '$activeLinkCount links',
      one: '1 link',
    );
    return '$_temp0';
  }

  @override
  String get embassyTopologyCanvasPending => 'Pending';

  @override
  String get embassyTopologyCanvasIssue => 'Issue';

  @override
  String get embassyTopologyCanvasManaged => 'Managed';

  @override
  String get embassyTopologyCanvasPeerNode => 'Peer node';

  @override
  String get embassyTopologyCanvasDirectory => 'Directory';

  @override
  String get embassyTopologyCanvasFrozen => 'Frozen';

  @override
  String embassyTopologyCanvasCountRoles(num count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count roles',
      one: '1 role',
    );
    return '$_temp0';
  }

  @override
  String embassyTopologyCanvasEventCountEvents(num eventCount) {
    String _temp0 = intl.Intl.pluralLogic(
      eventCount,
      locale: localeName,
      other: '$eventCount events',
      one: '1 event',
    );
    return '$_temp0';
  }

  @override
  String embassyTopologyCanvasActiveAgreementCountAgr(
      Object activeAgreementCount) {
    return '$activeAgreementCount agr.';
  }

  @override
  String embassyTopologyCanvasLinkCountLinks(num linkCount) {
    String _temp0 = intl.Intl.pluralLogic(
      linkCount,
      locale: localeName,
      other: '$linkCount links',
      one: '1 link',
    );
    return '$_temp0';
  }

  @override
  String get embassyTopologyCanvasZoomIn => 'Zoom in';

  @override
  String get embassyTopologyCanvasZoomOut => 'Zoom out';

  @override
  String get embassyTopologyCanvasFitToView => 'Fit to view';

  @override
  String get embassyTopologyPanelsHideNodeList => 'Hide node list';

  @override
  String get embassyTopologyPanelsSearchNodes => 'Search nodes';

  @override
  String get embassyTopologyPanelsManagedNodes => 'Managed nodes';

  @override
  String get embassyTopologyPanelsPeerNodes => 'Peer nodes';

  @override
  String get embassyTopologyPanelsConnectionInspector => 'Connection inspector';

  @override
  String get embassyTopologyPanelsNodeInspector => 'Node inspector';

  @override
  String get embassyTopologyPanelsHideInspector => 'Hide inspector';

  @override
  String get embassyTopologySelectionHint =>
      'Select a node or connection on the map to inspect and act on it.';

  @override
  String get embassyTopologyPanelsCopyAddress => 'Copy address';

  @override
  String get embassyTopologyPanelsNodeActions => 'Node actions';

  @override
  String get embassyTopologyPanelsVerifyAudit => 'Verify audit';

  @override
  String get embassyTopologyPanelsLiveEvents => 'Live events';

  @override
  String get embassyTopologyPanelsSelected => 'Selected';

  @override
  String embassyTopologyPanelsOkCountTotalOk(Object okCount, Object total) {
    return '$okCount/$total ok';
  }

  @override
  String get embassyTopologyPanelsComponentHealth => 'Component health';

  @override
  String get embassyTopologyPanelsWaitingForEvents => 'Waiting for events';

  @override
  String get embassyTopologyPanelsNodeWallet => 'Node wallet';

  @override
  String embassyTopologyPanelsKeyVersionVKeyVersion(Object keyVersion) {
    return 'Key version · v$keyVersion';
  }

  @override
  String get embassyTopologyPanelsAddAsManagedSession =>
      'Add as managed session';

  @override
  String get embassyTopologyPanelsOpenInPartners => 'Open in Partners';

  @override
  String get embassyTopologyPanelsViewAgreements => 'View agreements';

  @override
  String get embassyTopologyNoLinks =>
      'No active agreements or tool links between these nodes yet.';

  @override
  String get embassyTopologyPanelsCopy => 'Copy';

  @override
  String get embassyTopologyHttpsExample =>
      'Only an exact HTTPS origin is accepted (e.g. https://node-b.example:8443).';

  @override
  String get embassyTopologyPanelsThisNodeIsAlreadyOnTheMap =>
      'This node is already on the map.';

  @override
  String get embassyTopologyOriginHint =>
      'Enter the exact HTTPS origin of another Embassy node to manage.';

  @override
  String get embassyTopologyPanelsNodeHTTPSOrigin => 'Node HTTPS origin';

  @override
  String get embassyTopologyPanelsAddToMap => 'Add to map';

  @override
  String get embassyChatActionsExportAudit => 'Export Audit';

  @override
  String get embassyChatActionsDownload => 'Download';

  @override
  String get embassyChatActionsPairPeer => 'Pair Peer';

  @override
  String get embassyChatActionsConfirmPeer => 'Confirm Peer';

  @override
  String get embassyChatActionsRevokePeer => 'Revoke Peer';

  @override
  String get embassyChatActionsSaveTemplate => 'Save Template';

  @override
  String get embassyChatActionsEditTemplate => 'Edit Template';

  @override
  String get embassyChatActionsArchiveTemplate => 'Archive template';

  @override
  String get embassyChatActionsRestoreTemplate => 'Restore template';

  @override
  String get embassyChatActionsProposeAgreement => 'Propose Agreement';

  @override
  String get embassyChatActionsDecideAgreement => 'Decide Agreement';

  @override
  String get embassyChatActionsAgreementLore => 'Agreement Lore';

  @override
  String get embassyChatActionsBindAgent => 'Bind Agent';

  @override
  String get embassyChatActionsTrigger => 'Trigger';

  @override
  String get embassyChatActionsDecideReport => 'Decide Report';

  @override
  String get embassyChatActionsRetryDelivery => 'Retry Delivery';

  @override
  String get embassyChatActionsDispute => 'Dispute';

  @override
  String get embassyChatActionsAddLore => 'Add Lore';

  @override
  String get embassyChatActionsRemoveLore => 'Remove Lore';

  @override
  String get embassyChatActionsCreateLink => 'Create Link';

  @override
  String get embassyChatActionsDecideLink => 'Decide Link';

  @override
  String get embassyChatActionsGrantLink => 'Grant Link';

  @override
  String get embassyChatActionsRevokeLink => 'Revoke Link';

  @override
  String get embassyChatActionsAttachScope => 'Attach Scope';

  @override
  String get embassyChatActionsCreateJob => 'Create Job';

  @override
  String get embassyChatActionsCancelJob => 'Cancel Job';

  @override
  String get embassyChatActionsDecideJob => 'Decide Job';

  @override
  String get embassyChatActionsSavePolicy => 'Save Policy';

  @override
  String get embassyChatActionsDeletePolicy => 'Delete Policy';

  @override
  String get embassyChatActionsDiscover => 'Discover';

  @override
  String get embassyChatActionsImportSpec => 'Import Spec';

  @override
  String get embassyChatActionsConfirmImport => 'Confirm Import';

  @override
  String get embassyChatActionsApproveResync => 'Approve Resync';

  @override
  String get embassyChatActionsResyncService => 'Resync service';

  @override
  String get embassyChatActionsChangeServiceAuthentication =>
      'Change service authentication';

  @override
  String get embassyChatActionsUpdateTool => 'Update Tool';

  @override
  String get embassyChatActionsTestTool => 'Test Tool';

  @override
  String get embassyChatActionsUpdateSettings => 'Update Settings';

  @override
  String get embassyChatActionsTestModel => 'Test Model';

  @override
  String get embassyChatActionsChangeOfficer => 'Change Officer';

  @override
  String get embassyChatActionsCancelOfficer => 'Cancel Officer';

  @override
  String get embassyChatActionsFreeze => 'Freeze';

  @override
  String get embassyChatActionsUpdateNode => 'Update Node';

  @override
  String get embassyChatActionsRotateKey => 'Rotate Key';

  @override
  String get embassyChatActionsDeregister => 'Deregister';

  @override
  String get embassyChatEditorHealth => 'Health';

  @override
  String get embassyChatEditorIdentity => 'Identity';

  @override
  String get embassyChatEditorOverview => 'Overview';

  @override
  String get embassyChatEditorOfficers => 'Officers';

  @override
  String get embassyChatEditorPeers => 'Peers';

  @override
  String get embassyChatEditorDirectory => 'Directory';

  @override
  String get embassyChatEditorCapabilities => 'Capabilities';

  @override
  String get embassyChatEditorPendingJobs => 'Pending Jobs';

  @override
  String get embassyChatEditorJob => 'Job';

  @override
  String get embassyChatEditorVersions => 'Versions';

  @override
  String get embassyChatEditorWorkspace => 'Workspace';

  @override
  String get embassyChatEditorAgreement => 'Agreement';

  @override
  String get embassyChatEditorAssignments => 'Assignments';

  @override
  String get embassyChatEditorRun => 'Run';

  @override
  String get embassyChatEditorApproval => 'Approval';

  @override
  String get embassyChatEditorOutbox => 'Outbox';

  @override
  String get embassyChatEditorInbound => 'Inbound';

  @override
  String get embassyChatEditorReport => 'Report';

  @override
  String get embassyChatEditorReportPreview => 'Report preview';

  @override
  String get embassyChatEditorSearchLore => 'Search Lore';

  @override
  String get embassyChatEditorAudit => 'Audit';

  @override
  String get embassyChatEditorDevices => 'Devices';

  @override
  String get embassyChatEditorVerifyAudit => 'Verify Audit';

  @override
  String get embassyChatResultID => 'ID';

  @override
  String get embassyChatResultEnvelope => 'Envelope';

  @override
  String get embassyChatResultAssignment => 'Assignment';

  @override
  String get embassyChatResultAgent => 'Agent';

  @override
  String get embassyChatResultPeer => 'Peer';

  @override
  String get embassyChatResultAddress => 'Address';

  @override
  String get embassyChatResultEndpoint => 'Endpoint';

  @override
  String get embassyChatResultTitle => 'Title';

  @override
  String get embassyChatResultMaxAttempts => 'Max attempts';

  @override
  String get embassyChatResultLastError => 'Last error';

  @override
  String get embassyChatResultFailureReason => 'Failure reason';

  @override
  String get embassyChatResultTotal => 'Total';

  @override
  String get embassyChatResultCount => 'Count';

  @override
  String get embassyChatResultVersion => 'Version';

  @override
  String get embassyChatResultCreated => 'Created';

  @override
  String get embassyChatResultStarted => 'Started';

  @override
  String get embassyChatResultFinished => 'Finished';

  @override
  String get embassyChatResultChecked => 'Checked';

  @override
  String get embassyChatResultNextAttempt => 'Next attempt';

  @override
  String get embassyChatResultTime => 'Time';

  @override
  String get embassyChatResultActor => 'Actor';

  @override
  String get embassyChatResultAccept => 'Accept';

  @override
  String get embassyChatResultApprove => 'Approve';

  @override
  String get embassyChatResultDryRun => 'Dry run';

  @override
  String get embassyChatResultChainRPC => 'Chain RPC';

  @override
  String get embassyChatResultTerms => 'Terms';

  @override
  String get embassyChatResultCallsPerHour => 'Calls per hour';

  @override
  String get embassyChatResultOK => 'OK';

  @override
  String get embassyChatResultDegraded => 'Degraded';

  @override
  String get embassyChatResultDown => 'Down';

  @override
  String get embassyChatResultHasViolations => 'Has violations';

  @override
  String get embassyChatResultDisputed => 'Disputed';

  @override
  String get embassyUiLanguage => 'Language';

  @override
  String get embassyUiEnglish => 'English';

  @override
  String get embassyUiTurkish => 'Türkçe';

  @override
  String get embassyUiSortNewest => 'Newest first · Switch to oldest first';

  @override
  String get embassyUiSortOldest => 'Oldest first · Switch to newest first';

  @override
  String embassyUiDaily(Object time) {
    return 'Every day $time';
  }

  @override
  String embassyUiWeekdays(Object time) {
    return 'Weekdays $time';
  }

  @override
  String embassyUiWeekly(Object days, Object time) {
    return 'Every $days $time';
  }

  @override
  String embassyUiDays(Object value) {
    return '$value d';
  }

  @override
  String embassyUiHours(Object value) {
    return '$value h';
  }

  @override
  String embassyUiMinutes(Object value) {
    return '$value min';
  }

  @override
  String embassyUiSeconds(Object value) {
    return '$value s';
  }

  @override
  String embassyUiUntil(Object parts) {
    return 'in $parts';
  }

  @override
  String embassyUiConfidential(Object name) {
    return 'Confidential · $name';
  }

  @override
  String embassyUiCidrIndex(Object index) {
    return 'CIDR $index';
  }

  @override
  String get embassyUiCredentials => 'Username:password';

  @override
  String get embassyUiNodeUrl => 'https://node.example:8098';

  @override
  String get embassyUiPeerUrl => 'https://node-b.example:8443';

  @override
  String get embassyUiNetworkExample => '172.20.0.0/16';

  @override
  String get embassyUiAppTitle => 'Embassy';

  @override
  String get embassyErrorAdminCannotApprove =>
      'Administrators and Operators are not permitted to approve reports.';

  @override
  String get embassyErrorAdminCannotApproveNext =>
      'Sign in with an on-chain registered Officer wallet.';

  @override
  String get embassyErrorAgreementNotActive => 'Agreement is not active.';

  @override
  String get embassyErrorAgreementNotActiveNext => 'Check status/validity.';

  @override
  String get embassyErrorAuthFailed => 'Authentication failed.';

  @override
  String get embassyErrorAuthFailedNext => 'Reconnect wallet and retry.';

  @override
  String get embassyErrorBadRequest => 'Invalid request payload or parameters.';

  @override
  String get embassyErrorBadRequestNext => 'Verify request fields and retry.';

  @override
  String get embassyErrorChainWritesDisabled =>
      'Chain writes are off on this server.';

  @override
  String get embassyErrorChainWritesDisabledNext =>
      'Start the chain worker (USE_TEMPORAL=true) and retry.';

  @override
  String get embassyErrorConfigInvalid => 'Node configuration is invalid.';

  @override
  String get embassyErrorConfigInvalidNext =>
      'Fix the setting named in the node log and restart the node.';

  @override
  String get embassyErrorConflict =>
      'The request conflicts with the current state.';

  @override
  String get embassyErrorConflictNext => 'Reload the item and try again.';

  @override
  String get embassyErrorContractRevert =>
      'The smart contract rejected this transaction.';

  @override
  String get embassyErrorContractRevertNext =>
      'Check node, agreement, and signature state, then retry.';

  @override
  String get embassyErrorDryRunRequired =>
      'The bound agent has not passed its dry run yet.';

  @override
  String get embassyErrorDryRunRequiredNext =>
      'Run the dry run and fix what it reports before scheduling.';

  @override
  String get embassyErrorForbidden => 'You are not allowed to do this.';

  @override
  String get embassyErrorForbiddenNext =>
      'Sign in with an account that has the required permission.';

  @override
  String get embassyErrorForbiddenRoute =>
      'Route is not accessible on this port.';

  @override
  String get embassyErrorForbiddenRouteNext =>
      'Use the designated port for this endpoint.';

  @override
  String get embassyErrorHashMismatch =>
      'Report does not match the anchored hash.';

  @override
  String get embassyErrorHashMismatchNext => 'Dispute raised automatically.';

  @override
  String get embassyErrorInsufficientGas =>
      'The node wallet does not have enough native gas to pay for this transaction.';

  @override
  String get embassyErrorInsufficientGasNext =>
      'Fund the node operator wallet with MON and retry.';

  @override
  String get embassyErrorInternal => 'An internal node error occurred.';

  @override
  String get embassyErrorInternalNext => 'Check node logs with the request ID.';

  @override
  String get embassyErrorJobRejected => 'The recipient rejected the job.';

  @override
  String get embassyErrorJobRejectedNext =>
      'Contact the recipient\'s operator.';

  @override
  String get embassyErrorJobRejectedBlobFetch =>
      'Rejected: the recipient could not fetch or verify the payload.';

  @override
  String get embassyErrorJobRejectedBlobFetchNext =>
      'Check this node\'s blob endpoint and send again.';

  @override
  String get embassyErrorJobRejectedDuplicateBlob =>
      'Rejected: the same payload was already sent.';

  @override
  String get embassyErrorJobRejectedDuplicateBlobNext =>
      'Send a new job instead of repeating the old one.';

  @override
  String get embassyErrorJobRejectedKeyRevoked =>
      'Rejected: the recipient revoked the key used for this job.';

  @override
  String get embassyErrorJobRejectedKeyRevokedNext =>
      'Refresh the peer and send the job again.';

  @override
  String get embassyErrorJobRejectedLink =>
      'Rejected: the link was not active for this job.';

  @override
  String get embassyErrorJobRejectedLinkNext =>
      'Check the link with this peer and send again.';

  @override
  String get embassyErrorJobRejectedOfficer =>
      'Rejected by the recipient\'s Officer.';

  @override
  String get embassyErrorJobRejectedOfficerNext =>
      'Read the Officer\'s note and contact the recipient.';

  @override
  String get embassyErrorJobRejectedPolicyScope =>
      'Rejected: the tool or arguments are outside the agreed scope.';

  @override
  String get embassyErrorJobRejectedPolicyScopeNext =>
      'Ask the recipient to widen the link scope or policy.';

  @override
  String get embassyErrorJobRejectedQuota =>
      'Rejected: the recipient\'s quota or rate limit was reached.';

  @override
  String get embassyErrorJobRejectedQuotaNext =>
      'Wait and send the job again later.';

  @override
  String get embassyErrorJobRejectedSize =>
      'Rejected: the job payload is too large.';

  @override
  String get embassyErrorJobRejectedSizeNext => 'Send smaller arguments.';

  @override
  String get embassyErrorJobState =>
      'The job is no longer open for this action.';

  @override
  String get embassyErrorJobStateNext =>
      'Refresh the job; another decision already landed.';

  @override
  String get embassyErrorKeyStale =>
      'The recipient rotated its encryption key.';

  @override
  String get embassyErrorKeyStaleNext =>
      'Refresh the peer and send the job again.';

  @override
  String get embassyErrorLinkNotActive => 'No active link with this peer.';

  @override
  String get embassyErrorLinkNotActiveNext =>
      'Propose a link or ask the peer to accept it.';

  @override
  String get embassyErrorLinkState =>
      'The link is not in a state that allows this.';

  @override
  String get embassyErrorLinkStateNext =>
      'Refresh the link list and retry the step it shows.';

  @override
  String get embassyErrorLlmBadAnswer =>
      'The local model gave no usable answer.';

  @override
  String get embassyErrorLlmBadAnswerNext =>
      'Send the message again. If it keeps happening, word it differently.';

  @override
  String get embassyErrorLlmUnreachable => 'The local model did not respond.';

  @override
  String get embassyErrorLlmUnreachableNext =>
      'It may be stopped or out of memory. Check Settings > LLM.';

  @override
  String get embassyErrorMethodNotAllowed =>
      'This endpoint does not accept that HTTP method.';

  @override
  String get embassyErrorMethodNotAllowedNext =>
      'Use POST for JSON-RPC endpoints.';

  @override
  String get embassyErrorNodeFrozen =>
      'This node has been permanently frozen on-chain.';

  @override
  String get embassyErrorNodeFrozenNext =>
      'Deploy and register a new node wallet; frozen nodes cannot transact.';

  @override
  String get embassyErrorNodeInactive =>
      'This node is not active in the on-chain registry.';

  @override
  String get embassyErrorNodeInactiveNext =>
      'Complete node registration or re-register the node before transacting.';

  @override
  String get embassyErrorNotFound => 'Requested resource was not found.';

  @override
  String get embassyErrorNotFoundNext =>
      'Check the endpoint path and identifier.';

  @override
  String get embassyErrorNotOfficer =>
      'The signature does not come from an active Officer of this node.';

  @override
  String get embassyErrorNotOfficerNext =>
      'Sign with an Officer wallet that is set on chain for this node.';

  @override
  String get embassyErrorNoToolCall =>
      'The agent finished without calling any allowed tool.';

  @override
  String get embassyErrorNoToolCallNext =>
      'Use a model that supports tool calls, then run again.';

  @override
  String get embassyErrorOfficerPendingChain =>
      'Officer registration is awaiting finalized on-chain confirmation.';

  @override
  String get embassyErrorOfficerPendingChainNext =>
      'Wait for the OfficerSet transaction to finalize on Monad.';

  @override
  String get embassyErrorOwnerMismatch =>
      'The owner signature does not match the node\'s bound owner.';

  @override
  String get embassyErrorOwnerMismatchNext =>
      'Sign with the wallet address bound as the owner of this node.';

  @override
  String get embassyErrorPassphraseIncorrect =>
      'The vault passphrase is incorrect.';

  @override
  String get embassyErrorPassphraseIncorrectNext =>
      'Enter the passphrase chosen during node setup.';

  @override
  String get embassyErrorPassphraseTooShort =>
      'Vault passphrase must be at least 12 characters.';

  @override
  String get embassyErrorPassphraseTooShortNext =>
      'Choose a strong passphrase with 12 or more characters.';

  @override
  String get embassyErrorPayloadTooLarge =>
      'Request body exceeds the 2 MB limit.';

  @override
  String get embassyErrorPayloadTooLargeNext =>
      'Reduce the payload size below 2 MB and retry.';

  @override
  String get embassyErrorPeerClockSkew =>
      'The peer request time is more than 2 minutes off.';

  @override
  String get embassyErrorPeerClockSkewNext =>
      'Synchronise the node clock (NTP) and retry.';

  @override
  String get embassyErrorPeerReplay =>
      'This peer request was already received (replayed nonce).';

  @override
  String get embassyErrorPeerReplayNext =>
      'Send the request again with a fresh nonce.';

  @override
  String get embassyErrorPeerUntrusted => 'Peer is not trusted.';

  @override
  String get embassyErrorPeerUntrustedNext => 'Pair the peer first.';

  @override
  String get embassyErrorQuotaExhausted => 'Maximum number of runs reached.';

  @override
  String get embassyErrorQuotaExhaustedNext => 'Propose a new agreement.';

  @override
  String get embassyErrorRateLimited =>
      'Rate limit exceeded for this IP address.';

  @override
  String get embassyErrorRateLimitedNext =>
      'Wait briefly before sending more requests.';

  @override
  String get embassyErrorReportVoid => 'Agreement expired before decision.';

  @override
  String get embassyErrorReportVoidNext => '—';

  @override
  String get embassyErrorRerunLimitReached =>
      'This report was already rerun 3 times.';

  @override
  String get embassyErrorRerunLimitReachedNext =>
      'Reject it without a rerun, or adjust the binding and run again.';

  @override
  String get embassyErrorRoleMissing => 'This wallet has no role on this node.';

  @override
  String get embassyErrorRoleMissingNext => 'Ask the Administrator.';

  @override
  String get embassyErrorRpcUnreachable => 'Blockchain RPC is unreachable.';

  @override
  String get embassyErrorRpcUnreachableNext => 'Check RPC URL in Settings.';

  @override
  String get embassyErrorRunLimitReached =>
      'The agreement has used all of its runs.';

  @override
  String get embassyErrorRunLimitReachedNext =>
      'Propose a new agreement to continue.';

  @override
  String get embassyErrorScopeMismatch =>
      'The tool list changed after you reviewed it.';

  @override
  String get embassyErrorScopeMismatchNext =>
      'Review the current tool list and decide again.';

  @override
  String get embassyErrorServiceUnavailable =>
      'This feature is not available right now.';

  @override
  String get embassyErrorServiceUnavailableNext =>
      'Check the service configuration or try again later.';

  @override
  String get embassyErrorSetupInvalidState =>
      'Setup operation is not permitted in the current node state.';

  @override
  String get embassyErrorSetupInvalidStateNext =>
      'Check /setup/status and proceed from the active setup step.';

  @override
  String get embassyErrorSignatureInvalid => 'Signature could not be verified.';

  @override
  String get embassyErrorSignatureInvalidNext =>
      'Sign again with the officer wallet.';

  @override
  String get embassyErrorSpecParse => 'Specification could not be parsed.';

  @override
  String get embassyErrorSpecParseNext => 'Fix the spec and re-import.';

  @override
  String get embassyErrorSsrfBlocked => 'Target address is not allow-listed.';

  @override
  String get embassyErrorSsrfBlockedNext => 'Add the range in Settings.';

  @override
  String get embassyErrorStorageFull => 'Storage is full; operation refused.';

  @override
  String get embassyErrorStorageFullNext => 'Free disk space.';

  @override
  String get embassyErrorTamperDetected =>
      'The stored report no longer matches its approved and anchored hash; delivery stopped.';

  @override
  String get embassyErrorTamperDetectedNext =>
      'Check the node storage and the audit log; the report must be produced again.';

  @override
  String get embassyErrorTemplateInvalid =>
      'The report template is invalid or its example does not match it.';

  @override
  String get embassyErrorTemplateInvalidNext =>
      'Fix the schema or column list and the example record, then save again.';

  @override
  String get embassyErrorTermsMismatch =>
      'Terms do not match the on-chain record.';

  @override
  String get embassyErrorTermsMismatchNext => 'Reject the proposal.';

  @override
  String get embassyErrorToolConfidential =>
      'A confidential tool cannot be in an agent\'s allow-list.';

  @override
  String get embassyErrorToolConfidentialNext =>
      'Remove the tool from the allow-list or reclassify it in the tool catalogue.';

  @override
  String get embassyErrorToolDenied => 'Tool is not allowed for agents.';

  @override
  String get embassyErrorToolDeniedNext => 'Reclassify or choose another tool.';

  @override
  String get embassyErrorTxAmbiguous =>
      'Transaction submission timed out or returned an ambiguous outcome.';

  @override
  String get embassyErrorTxAmbiguousNext =>
      'Wait for confirmation and re-read chain state before retrying.';

  @override
  String get embassyErrorUnsupportedVersion =>
      'Peer API version not supported.';

  @override
  String get embassyErrorUnsupportedVersionNext => 'Upgrade the node.';

  @override
  String get embassyErrorUpstreamFailed =>
      'An upstream service returned an error.';

  @override
  String get embassyErrorUpstreamFailedNext =>
      'Try again later; if it persists, check the upstream service.';

  @override
  String get embassyErrorUpstreamTimeout =>
      'An upstream service did not answer in time.';

  @override
  String get embassyErrorUpstreamTimeoutNext => 'Try again later.';

  @override
  String get embassyErrorVaultLocked => 'The node vault is locked.';

  @override
  String get embassyErrorVaultLockedNext =>
      'Unlock the vault with the node passphrase (POST /setup/unlock).';

  @override
  String get embassyErrorWalletBlocked => 'Too many attempts.';

  @override
  String get embassyErrorWalletBlockedNext => 'Try again in 15 minutes.';

  @override
  String get embassyDetailEndpointFormat =>
      'LLM endpoint must be an HTTP(S) URL without credentials, query, or fragment';

  @override
  String get embassyDetailSettings => 'invalid dashboard settings';

  @override
  String get embassyDetailProviderLocked =>
      'LLM provider and endpoint are deployment settings when a deployment credential is configured';

  @override
  String get embassyDetailProviderUnknown => 'unknown LLM provider';

  @override
  String get embassyDetailCloudDisabled =>
      'cloud LLM is disabled by deployment policy';

  @override
  String get embassyDetailModelId => 'invalid LLM model ID';

  @override
  String get embassyDetailDataClass => 'invalid default data class';

  @override
  String get embassyDetailCidr => 'cidrs must contain valid IP prefixes';

  @override
  String get embassyDetailModelTest => 'invalid LLM test request';

  @override
  String get embassyDetailModelEndpoint => 'invalid LLM endpoint';

  @override
  String get embassyDetailIdentity =>
      'supply one of displayName or blobEndpoint';

  @override
  String get embassyDetailDispute =>
      'manual dispute requires a finalized receipt and a verified report that is not already disputed';

  @override
  String get embassyDetailFileType => 'Choose a .csv or .xlsx file.';

  @override
  String get embassyDetailFileOldExcel =>
      'This is an old .xls workbook. Save it as .xlsx in Excel and try again.';

  @override
  String get embassyDetailFileMacros =>
      'Workbooks with macros are not accepted. Save a copy as .xlsx and try again.';

  @override
  String get embassyDetailFileEncrypted =>
      'The workbook is password protected. Remove the password and try again.';

  @override
  String get embassyDetailFileUnreadable =>
      'The file is damaged or is not the type its name says.';

  @override
  String get embassyDetailFileEmpty => 'The file has no table.';

  @override
  String get embassyDetailFileTooLarge =>
      'The file is too large: 5 MB, 50,000 rows and 200 columns at most. A few example rows are enough.';

  @override
  String get embassyDetailFileSheet =>
      'That sheet is not in the file or is empty.';

  @override
  String get embassyDetailFileHeaderRow =>
      'That row cannot be the header: it is empty or not in the file.';

  @override
  String get embassyUiJson => 'JSON';

  @override
  String get embassyUiText => 'TEXT';

  @override
  String get embassyUiJsonObject => 'JSON object';

  @override
  String get embassyUiUnix => 'Unix (UTC)';

  @override
  String embassyUiVersion(Object number) {
    return 'v$number';
  }

  @override
  String embassyUiVersionTitle(Object number, Object name) {
    return 'v$number · $name';
  }

  @override
  String embassyUiBytes(Object count) {
    return '$count B';
  }

  @override
  String embassyUiLatency(Object value) {
    return '$value ms';
  }

  @override
  String get embassyUiChangeProject => 'Change project';

  @override
  String get embassyUiMoveProject => 'Move to project';

  @override
  String embassyUiLoreId(Object id) {
    return 'Lore #$id';
  }

  @override
  String embassyUiLoreBound(Object id) {
    return 'Bound Lore Knowledge Base #$id';
  }

  @override
  String embassyUiToolsBound(Object slug) {
    return 'Bound MCP Toolset: $slug';
  }

  @override
  String embassyUiMoreRecords(Object count) {
    return '$count+ records';
  }

  @override
  String embassyUiRollingQuota(num count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count jobs in the last hour',
      one: '1 job in the last hour',
    );
    return '$_temp0';
  }

  @override
  String embassyUiQuotaRemaining(Object count) {
    return 'Remaining: $count';
  }

  @override
  String embassyUiNextSlot(Object date) {
    return 'Next slot: $date';
  }

  @override
  String embassyUiLastCheck(Object date) {
    return 'Last check: $date';
  }

  @override
  String get embassyUiAuditObjectHint => 'Object / agreement id · Hash / Tx';

  @override
  String get embassyUiBooleanHint => 'true / false';

  @override
  String embassyUiFingerprint(Object version, Object fingerprint) {
    return 'SHA-256 · v$version\n$fingerprint';
  }

  @override
  String embassyUiUtc(Object value) {
    return '$value · UTC';
  }

  @override
  String get embassyUiWebDescription =>
      'Manage your organisation’s Embassy node, agreements, tools, jobs, reports and audit log.';

  @override
  String embassyAuditEventsMismatch(String event, String detail) {
    return 'On-chain event mismatch ($event): $detail';
  }

  @override
  String get embassySettingsNotifPanelLabel => 'Panel bell notifications';

  @override
  String get embassySettingsNotifPanelDesc =>
      'Show node notifications in the dashboard bell. Changes take effect immediately without restarting.';

  @override
  String get embassySettingsNotifApprovalsLabel => 'Approval requests';

  @override
  String get embassySettingsNotifApprovalsDesc =>
      'Reports, inbound jobs, agreement proposals, pairing requests, and tool links waiting for action.';

  @override
  String get embassySettingsNotifRemindersLabel => 'Approval reminders';

  @override
  String get embassySettingsNotifRemindersDesc =>
      '24-hour and 72-hour reminders for pending report approvals.';

  @override
  String get embassySettingsNotifDeliveriesLabel => 'Runs and deliveries';

  @override
  String get embassySettingsNotifDeliveriesDesc =>
      'Failed runs, blocked or dead deliveries, and received reports.';

  @override
  String get embassySettingsNotifAgreementsLabel =>
      'Agreements, peers, and links';

  @override
  String get embassySettingsNotifAgreementsDesc =>
      'Lifecycle updates for agreements, trusted peers, tool links, and remote jobs.';

  @override
  String get embassySettingsNotifHealthLabel => 'Health and integrity alerts';

  @override
  String get embassySettingsNotifHealthDesc =>
      'Node component outages and audit integrity alerts.';

  @override
  String get embassySettingsNotifScopeNote =>
      'Notifications appear in the panel and, if you turn it on, on your device. Email, Slack and webhook are not supported in this release.';

  @override
  String get embassyExternalTitle => 'External MCP connections';

  @override
  String get embassyExternalIntro =>
      'Claude and Codex connect to this node with your permission. They can use only the records and tools you choose.';

  @override
  String get embassyExternalHow => 'HOW TO CONNECT';

  @override
  String get embassyExternalConnections => 'CONNECTIONS';

  @override
  String get embassyExternalDownloadTitle => 'Download the connection program.';

  @override
  String get embassyExternalDownloadBody =>
      'Open the downloaded file once. The node stays off the internet.';

  @override
  String get embassyExternalDownloadAction => 'Download for Windows';

  @override
  String get embassyExternalDownloadMissing =>
      'This node has no download. Ask the person who set up the node for the program.';

  @override
  String get embassyExternalDownloadFailed =>
      'Could not download the program. Try again.';

  @override
  String get embassyExternalDownloadPhone =>
      'Set this up on the computer that runs the node. Download the program there.';

  @override
  String get embassyExternalCommandTitle =>
      'Paste this command into PowerShell.';

  @override
  String get embassyExternalConfigTitle => 'Add this to the settings file.';

  @override
  String get embassyExternalConfigBody => 'Settings › Developer › Edit config.';

  @override
  String get embassyExternalConfigUser => 'user';

  @override
  String get embassyExternalAskTitle =>
      'Reopen the app and write this in the chat.';

  @override
  String get embassyExternalAskText =>
      'call the embassy_connect tool and show me the link and the code';

  @override
  String get embassyExternalOpenTitle => 'Open the link you get.';

  @override
  String get embassyExternalOpenBody =>
      'Compare the code, choose permissions and sign with your wallet.';

  @override
  String get embassyExternalCopy => 'Copy';

  @override
  String get embassyExternalEmptyTitle => 'No app connected yet';

  @override
  String get embassyExternalEmptyBody =>
      'The app appears here once you finish the steps and sign. You can change its permissions or revoke its access here.';

  @override
  String get embassyExternalRule =>
      'Access stays open for up to 8 hours. Pairing is remembered for 30 days.';

  @override
  String embassyExternalOptions(String client) {
    return '$client options';
  }

  @override
  String get embassyExternalManage => 'Manage permissions';

  @override
  String get embassyExternalRevoke => 'Revoke access';

  @override
  String embassyExternalRevokeAsk(String client) {
    return 'Revoke access for $client?';
  }

  @override
  String get embassyExternalRevokeBody =>
      'The app can no longer use this node. To connect it again you pair it from the start.';

  @override
  String get embassyExternalSumRead => 'Reading';

  @override
  String get embassyExternalSumWrite => 'managing operations';

  @override
  String get embassyExternalSumReports => 'report contents';

  @override
  String embassyExternalSumTools(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count organization tools',
      one: '1 organization tool',
    );
    return '$_temp0';
  }

  @override
  String embassyExternalSumAnd(String first, String last) {
    return '$first and $last';
  }

  @override
  String get embassyExternalSumNone => 'No permissions';

  @override
  String get embassyExternalUsedNever => 'Not used yet.';

  @override
  String get embassyExternalUsedNow => 'Used just now.';

  @override
  String embassyExternalUsed(String time) {
    return 'Used $time ago.';
  }

  @override
  String embassyExternalOpenFor(String time) {
    return 'Access stays open for another $time.';
  }

  @override
  String get embassyExternalExpired =>
      'Access has expired. To renew it, call embassy_connect in the chat.';

  @override
  String embassyExternalDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count days',
      one: '1 day',
    );
    return '$_temp0';
  }

  @override
  String embassyExternalHours(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count hours',
      one: '1 hour',
    );
    return '$_temp0';
  }

  @override
  String embassyExternalMinutes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count minutes',
      one: '1 minute',
    );
    return '$_temp0';
  }

  @override
  String embassyExternalPairTitle(String client) {
    return '$client wants to connect';
  }

  @override
  String get embassyExternalPairIntro =>
      'The request came from this computer. Reject it if the code differs from the one in your chat.';

  @override
  String embassyExternalEditTitle(String client) {
    return '$client permissions';
  }

  @override
  String get embassyExternalEditIntro =>
      'The new permissions apply once you sign. Access is renewed for up to 8 hours.';

  @override
  String get embassyExternalCode => 'CODE';

  @override
  String embassyExternalCodeBody(String time) {
    return 'Compare it with the code in your chat. The code is valid for another $time.';
  }

  @override
  String get embassyExternalState => 'STATUS';

  @override
  String embassyExternalPrivacy(String client) {
    String _temp0 = intl.Intl.selectLogic(
      client,
      {
        'codex': 'What Codex reads goes to OpenAI’s servers.',
        'desktop': 'What Claude Desktop reads goes to Claude’s servers.',
        'other': 'What Claude Code reads goes to Claude’s servers.',
      },
    );
    return '$_temp0 Signing costs nothing. Access stays open for up to 8 hours and you can revoke it at any time.';
  }

  @override
  String get embassyExternalCan => 'WHAT MAY IT DO?';

  @override
  String get embassyExternalRead => 'Read records';

  @override
  String get embassyExternalReadTag => '· recommended';

  @override
  String get embassyExternalReadBody =>
      'Sees agreements, jobs, deliveries and audit records.';

  @override
  String get embassyExternalWrite => 'Manage operations';

  @override
  String get embassyExternalWriteBody =>
      'Does most operations, such as starting a job, without asking you. Agreement and report decisions still wait for your approval in the panel.';

  @override
  String get embassyExternalReports => 'Report contents';

  @override
  String get embassyExternalReportsBody => 'Reads the data inside reports.';

  @override
  String get embassyExternalTools => 'ORGANIZATION TOOLS';

  @override
  String get embassyExternalToolsNote =>
      'The tools you choose run without asking you.';

  @override
  String get embassyExternalToolStock => 'Stock query';

  @override
  String get embassyExternalToolStockBody =>
      'Returns the stock level of products.';

  @override
  String get embassyExternalToolLowStock => 'Low stock';

  @override
  String get embassyExternalToolLowStockBody =>
      'Lists the products that are running low.';

  @override
  String get embassyExternalToolShipments => 'Shipments';

  @override
  String get embassyExternalToolShipmentsBody =>
      'Lists the shipments and their status.';

  @override
  String get embassyExternalToolConsignees => 'Consignees';

  @override
  String get embassyExternalToolConsigneesBody =>
      'Lists the consignees of the shipments.';

  @override
  String get embassyExternalSign => 'Sign with wallet and connect';

  @override
  String get embassyExternalSignEdit => 'Sign with wallet and save';

  @override
  String embassyExternalConnected(String client) {
    return '$client is connected';
  }

  @override
  String get embassyExternalConnectedBody =>
      'Go back to the chat and ask your question.';

  @override
  String get embassyExternalDenied => 'Request rejected';

  @override
  String get embassyExternalDeniedBody =>
      'The code no longer works. Nothing was connected.';

  @override
  String get embassyExternalSee => 'See connections';

  @override
  String get embassyExternalLinkBad => 'This link is no longer valid';

  @override
  String get embassyExternalLinkBadBody =>
      'It may have expired, been used, or belong to another wallet. Call embassy_connect in the chat again.';

  @override
  String get embassyExternalReviewBadBody =>
      'It may have expired or belong to another wallet. Ask the app in the chat for a new one.';

  @override
  String get embassyExternalLoadFailed => 'Could not load connections';

  @override
  String get embassyExternalLoadFailedBody =>
      'The node did not answer. Try again.';

  @override
  String get embassyExternalFailed =>
      'Not completed. Check your wallet, your role and the time left on the link.';

  @override
  String get embassyExternalOff => 'External MCP is off on this node';

  @override
  String get embassyExternalOffBody =>
      'Claude and Codex cannot connect right now. The person who set up the node can turn it on from the server.';

  @override
  String get embassyExternalOffRemote =>
      'Claude and Codex cannot connect to this node. It runs on a remote server and the connection program works only with a node on your own computer.';

  @override
  String get embassyExternalOffSetting =>
      'Add this line to the node’s settings file.';

  @override
  String get embassyExternalOffRestart => 'Restart the node.';

  @override
  String get embassyExternalOffUnlock =>
      'Unlock the vault again from the panel.';

  @override
  String get embassyExternalOffUnlockBody => 'Restarting locks the vault.';

  @override
  String get embassyExternalCheckAgain => 'Check again';

  @override
  String embassyExternalReviewIntro(String client) {
    return '$client prepared this operation. Check the details before you continue.';
  }

  @override
  String embassyExternalReviewTime(String time) {
    return 'The request is valid for another $time.';
  }

  @override
  String get embassyExternalReviewNote =>
      'Nothing runs until you continue. Operations that need a signature also open your wallet.';

  @override
  String get embassyExternalReviewDetails => 'DETAILS';

  @override
  String get embassyExternalReviewNoDetails =>
      'This operation has no extra details.';

  @override
  String get embassyExternalReviewContinue => 'Review and continue';

  @override
  String get embassyExternalReviewPending => 'Waiting for you';

  @override
  String get embassyExternalReviewProcessing => 'In progress';

  @override
  String get embassyExternalReviewDone => 'Done. You can go back to the chat.';

  @override
  String get embassyExternalReviewClosed =>
      'This request is closed. Ask for a new one in the chat.';

  @override
  String get gmPlanMode => 'Plan';

  @override
  String get gmWorkMode => 'Work';

  @override
  String get gmStartWork => 'Start in Work';

  @override
  String get gmStop => 'Stop';

  @override
  String get gmStepDone => 'Done';

  @override
  String get gmStepRunning => 'Running';

  @override
  String get gmStepWaiting => 'Needs your approval';

  @override
  String get gmStepFailed => 'Failed';

  @override
  String get gmStepQueued => 'Up next';

  @override
  String gmStepTools(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count tools',
      one: '1 tool',
    );
    return '$_temp0';
  }

  @override
  String gmStepSeconds(int seconds) {
    return '$seconds s';
  }

  @override
  String gmWorkProgress(int step) {
    return 'Step $step';
  }

  @override
  String get embassyWorkStart => 'Start the plan';

  @override
  String get embassyWorkRunning =>
      'The team is working on the plan. Nothing changes without your approval.';

  @override
  String embassyWorkWaiting(int step) {
    return 'Step $step needs your approval before the team goes on.';
  }

  @override
  String get embassyWorkDone => 'Plan finished';

  @override
  String embassyWorkStopped(int step) {
    return 'The work stopped at step $step. Finished steps are saved, so the team can go on from there.';
  }

  @override
  String get embassyWorkContinue => 'Continue';

  @override
  String get embassyWorkRetry => 'Try this step again';

  @override
  String get embassyWorkBackToPlan => 'Back to the plan';

  @override
  String get embassyWorkStepRunning =>
      'The node\'s own model is working on this step. This can take a few minutes.';

  @override
  String get embassyWorkApplied => 'You approved this change.';

  @override
  String get embassyWorkRejected => 'You rejected this change.';

  @override
  String embassyWorkRead(String items) {
    return 'Read: $items';
  }

  @override
  String get embassyWorkStopFirst => 'Stop the work to write a message';

  @override
  String get embassyWorkAsk => 'Ask the team something';

  @override
  String get embassyEventDungeonMasterStep => 'Dungeon Master ran a plan step';

  @override
  String get embassyEventDungeonMasterDecision =>
      'A change Dungeon Master proposed was decided';

  @override
  String embassyActivityAgents(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count agents',
      one: '1 agent',
    );
    return '$_temp0';
  }

  @override
  String embassyActivityAgent(String name) {
    return '$name was called';
  }

  @override
  String get embassyActivityThinking => 'Thinking';

  @override
  String get embassyActivityThought => 'Thought';

  @override
  String embassyActivityReading(String name) {
    return 'Reading: $name';
  }

  @override
  String embassyActivityRead(String name) {
    return 'Read: $name';
  }

  @override
  String embassyActivityReadFailed(String name) {
    return 'Could not read: $name';
  }

  @override
  String embassyActivityApproval(String name) {
    return 'Asked for approval: $name';
  }

  @override
  String get embassyActivityHidden =>
      'Not shown because it may contain a secret.';

  @override
  String get embassyActivityNothing => 'There was no record.';

  @override
  String get embassyActivityTitle => 'What the team did';

  @override
  String get gmStepResult => 'Result';

  @override
  String get embassyWorkUnchanged => 'This step changed nothing on the node.';
}
