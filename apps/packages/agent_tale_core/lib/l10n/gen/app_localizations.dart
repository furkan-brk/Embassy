import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:intl/intl.dart' as intl;

import 'app_localizations_en.dart';
import 'app_localizations_tr.dart';

// ignore_for_file: type=lint

/// Callers can lookup localized strings with an instance of AppLocalizations
/// returned by `AppLocalizations.of(context)`.
///
/// Applications need to include `AppLocalizations.delegate()` in their app's
/// `localizationDelegates` list, and the locales they support in the app's
/// `supportedLocales` list. For example:
///
/// ```dart
/// import 'gen/app_localizations.dart';
///
/// return MaterialApp(
///   localizationsDelegates: AppLocalizations.localizationsDelegates,
///   supportedLocales: AppLocalizations.supportedLocales,
///   home: MyApplicationHome(),
/// );
/// ```
///
/// ## Update pubspec.yaml
///
/// Please make sure to update your pubspec.yaml to include the following
/// packages:
///
/// ```yaml
/// dependencies:
///   # Internationalization support.
///   flutter_localizations:
///     sdk: flutter
///   intl: any # Use the pinned version from flutter_localizations
///
///   # Rest of dependencies
/// ```
///
/// ## iOS Applications
///
/// iOS applications define key application metadata, including supported
/// locales, in an Info.plist file that is built into the application bundle.
/// To configure the locales supported by your app, you’ll need to edit this
/// file.
///
/// First, open your project’s ios/Runner.xcworkspace Xcode workspace file.
/// Then, in the Project Navigator, open the Info.plist file under the Runner
/// project’s Runner folder.
///
/// Next, select the Information Property List item, select Add Item from the
/// Editor menu, then select Localizations from the pop-up menu.
///
/// Select and expand the newly-created Localizations item then, for each
/// locale your application supports, add a new item and select the locale
/// you wish to add from the pop-up menu in the Value field. This list should
/// be consistent with the languages listed in the AppLocalizations.supportedLocales
/// property.
abstract class AppLocalizations {
  AppLocalizations(String locale)
      : localeName = intl.Intl.canonicalizedLocale(locale.toString());

  final String localeName;

  static AppLocalizations of(BuildContext context) {
    return Localizations.of<AppLocalizations>(context, AppLocalizations)!;
  }

  static const LocalizationsDelegate<AppLocalizations> delegate =
      _AppLocalizationsDelegate();

  /// A list of this localizations delegate along with the default localizations
  /// delegates.
  ///
  /// Returns a list of localizations delegates containing this delegate along with
  /// GlobalMaterialLocalizations.delegate, GlobalCupertinoLocalizations.delegate,
  /// and GlobalWidgetsLocalizations.delegate.
  ///
  /// Additional delegates can be added by appending to this list in
  /// MaterialApp. This list does not have to be used at all if a custom list
  /// of delegates is preferred or required.
  static const List<LocalizationsDelegate<dynamic>> localizationsDelegates =
      <LocalizationsDelegate<dynamic>>[
    delegate,
    GlobalMaterialLocalizations.delegate,
    GlobalCupertinoLocalizations.delegate,
    GlobalWidgetsLocalizations.delegate,
  ];

  /// A list of this localizations delegate's supported locales.
  static const List<Locale> supportedLocales = <Locale>[
    Locale('en'),
    Locale('tr')
  ];

  /// No description provided for @runDispatch.
  ///
  /// In en, this message translates to:
  /// **'Workflow dispatch'**
  String get runDispatch;

  /// No description provided for @runApproval.
  ///
  /// In en, this message translates to:
  /// **'Approval'**
  String get runApproval;

  /// No description provided for @runExternal.
  ///
  /// In en, this message translates to:
  /// **'External action'**
  String get runExternal;

  /// No description provided for @runAccepted.
  ///
  /// In en, this message translates to:
  /// **'Acknowledged'**
  String get runAccepted;

  /// No description provided for @runRejected.
  ///
  /// In en, this message translates to:
  /// **'Rejected'**
  String get runRejected;

  /// No description provided for @runApproved.
  ///
  /// In en, this message translates to:
  /// **'Approved'**
  String get runApproved;

  /// No description provided for @runCheckReceipt.
  ///
  /// In en, this message translates to:
  /// **'Receipt unconfirmed. Check before resending.'**
  String get runCheckReceipt;

  /// No description provided for @dmProject.
  ///
  /// In en, this message translates to:
  /// **'Continue in a project'**
  String get dmProject;

  /// No description provided for @dmGoal.
  ///
  /// In en, this message translates to:
  /// **'Project goal'**
  String get dmGoal;

  /// No description provided for @dmGoalHint.
  ///
  /// In en, this message translates to:
  /// **'For example, identify next month’s shipping risks'**
  String get dmGoalHint;

  /// No description provided for @dmEvidence.
  ///
  /// In en, this message translates to:
  /// **'Lore comparison'**
  String get dmEvidence;

  /// No description provided for @dmNoSource.
  ///
  /// In en, this message translates to:
  /// **'Continue without a source'**
  String get dmNoSource;

  /// No description provided for @dmSourcesUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Lore is unavailable. Retry to attach a source.'**
  String get dmSourcesUnavailable;

  /// No description provided for @dmLocal.
  ///
  /// In en, this message translates to:
  /// **'Research and execution use a local model. No extra credits or external actions.'**
  String get dmLocal;

  /// No description provided for @dmSuggest.
  ///
  /// In en, this message translates to:
  /// **'Suggest a research team'**
  String get dmSuggest;

  /// No description provided for @dmResearch.
  ///
  /// In en, this message translates to:
  /// **'Research'**
  String get dmResearch;

  /// No description provided for @dmApplication.
  ///
  /// In en, this message translates to:
  /// **'Execution plan'**
  String get dmApplication;

  /// No description provided for @dmTree.
  ///
  /// In en, this message translates to:
  /// **'Party tree'**
  String get dmTree;

  /// No description provided for @dmLead.
  ///
  /// In en, this message translates to:
  /// **'Lead agent'**
  String get dmLead;

  /// No description provided for @dmSequential.
  ///
  /// In en, this message translates to:
  /// **'Sequential'**
  String get dmSequential;

  /// No description provided for @dmParallel.
  ///
  /// In en, this message translates to:
  /// **'Parallel'**
  String get dmParallel;

  /// No description provided for @dmRecent.
  ///
  /// In en, this message translates to:
  /// **'Recent runs'**
  String get dmRecent;

  /// No description provided for @dmNoRuns.
  ///
  /// In en, this message translates to:
  /// **'No runs yet.'**
  String get dmNoRuns;

  /// No description provided for @dmCatalog.
  ///
  /// In en, this message translates to:
  /// **'Agents searched'**
  String get dmCatalog;

  /// No description provided for @dmRestricted.
  ///
  /// In en, this message translates to:
  /// **'Other matches requiring access'**
  String get dmRestricted;

  /// No description provided for @dmInstance.
  ///
  /// In en, this message translates to:
  /// **'Personal instance'**
  String get dmInstance;

  /// No description provided for @dmCalls.
  ///
  /// In en, this message translates to:
  /// **'Maximum agent calls'**
  String get dmCalls;

  /// No description provided for @dmRunResearch.
  ///
  /// In en, this message translates to:
  /// **'Start research'**
  String get dmRunResearch;

  /// No description provided for @dmPrepare.
  ///
  /// In en, this message translates to:
  /// **'Prepare a plan from these findings'**
  String get dmPrepare;

  /// No description provided for @dmApprove.
  ///
  /// In en, this message translates to:
  /// **'Approve the plan and Party tree'**
  String get dmApprove;

  /// No description provided for @dmJoint.
  ///
  /// In en, this message translates to:
  /// **'Approval covers these tasks and this team together. The plan runs once.'**
  String get dmJoint;

  /// No description provided for @dmCancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel run'**
  String get dmCancel;

  /// No description provided for @dmHome.
  ///
  /// In en, this message translates to:
  /// **'Back to projects'**
  String get dmHome;

  /// No description provided for @dmResult.
  ///
  /// In en, this message translates to:
  /// **'Result'**
  String get dmResult;

  /// No description provided for @dmDraft.
  ///
  /// In en, this message translates to:
  /// **'Draft'**
  String get dmDraft;

  /// No description provided for @dmQueued.
  ///
  /// In en, this message translates to:
  /// **'Queued'**
  String get dmQueued;

  /// No description provided for @dmAwaiting.
  ///
  /// In en, this message translates to:
  /// **'Awaiting approval'**
  String get dmAwaiting;

  /// No description provided for @dmRunning.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get dmRunning;

  /// No description provided for @dmComplete.
  ///
  /// In en, this message translates to:
  /// **'Completed'**
  String get dmComplete;

  /// No description provided for @dmCancelled.
  ///
  /// In en, this message translates to:
  /// **'Cancelled'**
  String get dmCancelled;

  /// No description provided for @dmBlocked.
  ///
  /// In en, this message translates to:
  /// **'Access or version changed'**
  String get dmBlocked;

  /// No description provided for @dmInterrupted.
  ///
  /// In en, this message translates to:
  /// **'Interrupted'**
  String get dmInterrupted;

  /// No description provided for @dmFailed.
  ///
  /// In en, this message translates to:
  /// **'Not completed'**
  String get dmFailed;

  /// No description provided for @dmNoTeam.
  ///
  /// In en, this message translates to:
  /// **'No agents are available to you. Check access.'**
  String get dmNoTeam;

  /// No description provided for @dmPartialSearch.
  ///
  /// In en, this message translates to:
  /// **'Partial search. The local model could not prepare a plan. Showing keyword matches.'**
  String get dmPartialSearch;

  /// No description provided for @dmFailure.
  ///
  /// In en, this message translates to:
  /// **'Request failed. Check the connection, local model and source access. Verify the run in recent history.'**
  String get dmFailure;

  /// No description provided for @finterBasketNote.
  ///
  /// In en, this message translates to:
  /// **'The customer saw this offer at checkout. Only the receipt amount linked to the redeemed coupon is shown.'**
  String get finterBasketNote;

  /// No description provided for @finterLinkedBasket.
  ///
  /// In en, this message translates to:
  /// **'Linked receipt total'**
  String get finterLinkedBasket;

  /// No description provided for @loreSavedSources.
  ///
  /// In en, this message translates to:
  /// **'Saved comparisons'**
  String get loreSavedSources;

  /// No description provided for @loreCompareSources.
  ///
  /// In en, this message translates to:
  /// **'Compare sources'**
  String get loreCompareSources;

  /// No description provided for @loreSaveSources.
  ///
  /// In en, this message translates to:
  /// **'Save comparison'**
  String get loreSaveSources;

  /// No description provided for @loreClearSelection.
  ///
  /// In en, this message translates to:
  /// **'Clear selection'**
  String get loreClearSelection;

  /// No description provided for @loreSourcesUnavailable.
  ///
  /// In en, this message translates to:
  /// **'A source may have been deleted, access may have changed, or a service may be unavailable. Check the sources again.'**
  String get loreSourcesUnavailable;

  /// No description provided for @loreNoSavedSources.
  ///
  /// In en, this message translates to:
  /// **'No comparisons yet. Select up to eight search results to save a comparison.'**
  String get loreNoSavedSources;

  /// No description provided for @loreSourceChanged.
  ///
  /// In en, this message translates to:
  /// **'Source changed'**
  String get loreSourceChanged;

  /// No description provided for @loreReviewAgain.
  ///
  /// In en, this message translates to:
  /// **'A source changed before saving. Review the updated content and save again.'**
  String get loreReviewAgain;

  /// No description provided for @loreOriginCount.
  ///
  /// In en, this message translates to:
  /// **'Distinct origins / selected sources'**
  String get loreOriginCount;

  /// No description provided for @loreNewDecision.
  ///
  /// In en, this message translates to:
  /// **'Sources have changed. Save the updated sources and approve a new plan before starting another run.'**
  String get loreNewDecision;

  /// No description provided for @loreAffectedUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Linked Party runs are currently unavailable.'**
  String get loreAffectedUnavailable;

  /// No description provided for @loreNoAffected.
  ///
  /// In en, this message translates to:
  /// **'No Party runs use this comparison.'**
  String get loreNoAffected;

  /// No description provided for @loreAffected.
  ///
  /// In en, this message translates to:
  /// **'Runs using these sources'**
  String get loreAffected;

  /// No description provided for @loreAtSave.
  ///
  /// In en, this message translates to:
  /// **'When saved'**
  String get loreAtSave;

  /// No description provided for @loreNow.
  ///
  /// In en, this message translates to:
  /// **'Current version'**
  String get loreNow;

  /// No description provided for @runCreditsConfirmed.
  ///
  /// In en, this message translates to:
  /// **'Debited'**
  String get runCreditsConfirmed;

  /// No description provided for @runMemoryRecorded.
  ///
  /// In en, this message translates to:
  /// **'Saved'**
  String get runMemoryRecorded;

  /// No description provided for @runMemorySkipped.
  ///
  /// In en, this message translates to:
  /// **'Skipped by policy'**
  String get runMemorySkipped;

  /// No description provided for @runMemoryPartial.
  ///
  /// In en, this message translates to:
  /// **'Some entries skipped'**
  String get runMemoryPartial;

  /// No description provided for @runReceiptPending.
  ///
  /// In en, this message translates to:
  /// **'Pending'**
  String get runReceiptPending;

  /// No description provided for @runReceiptUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unconfirmed'**
  String get runReceiptUnknown;

  /// No description provided for @runReceiptUnneeded.
  ///
  /// In en, this message translates to:
  /// **'Not required'**
  String get runReceiptUnneeded;

  /// No description provided for @runHistoryUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Run history is unavailable.'**
  String get runHistoryUnavailable;

  /// No description provided for @runHistoryLegacy.
  ///
  /// In en, this message translates to:
  /// **'This run predates detailed receipts.'**
  String get runHistoryLegacy;

  /// No description provided for @finterDecisionHistory.
  ///
  /// In en, this message translates to:
  /// **'Decision history'**
  String get finterDecisionHistory;

  /// No description provided for @finterHistoryProposed.
  ///
  /// In en, this message translates to:
  /// **'Offer prepared'**
  String get finterHistoryProposed;

  /// No description provided for @finterHistoryApproved.
  ///
  /// In en, this message translates to:
  /// **'Approved'**
  String get finterHistoryApproved;

  /// No description provided for @finterHistorySnoozed.
  ///
  /// In en, this message translates to:
  /// **'Postponed'**
  String get finterHistorySnoozed;

  /// No description provided for @finterHistoryDismissed.
  ///
  /// In en, this message translates to:
  /// **'Dismissed'**
  String get finterHistoryDismissed;

  /// No description provided for @finterHistoryStarted.
  ///
  /// In en, this message translates to:
  /// **'Campaign started'**
  String get finterHistoryStarted;

  /// No description provided for @finterHistoryStopped.
  ///
  /// In en, this message translates to:
  /// **'Campaign stopped'**
  String get finterHistoryStopped;

  /// No description provided for @finterHistoryMeasured.
  ///
  /// In en, this message translates to:
  /// **'Measurement completed'**
  String get finterHistoryMeasured;

  /// No description provided for @finterHistoryGap.
  ///
  /// In en, this message translates to:
  /// **'Average days between visits'**
  String get finterHistoryGap;

  /// No description provided for @finterHistoryLastVisit.
  ///
  /// In en, this message translates to:
  /// **'Days since last visit'**
  String get finterHistoryLastVisit;

  /// No description provided for @finterHistoryNoEvents.
  ///
  /// In en, this message translates to:
  /// **'No recorded decisions yet.'**
  String get finterHistoryNoEvents;

  /// No description provided for @finterHistoryRule.
  ///
  /// In en, this message translates to:
  /// **'Rule-based offer'**
  String get finterHistoryRule;

  /// No description provided for @finterHistoryAssisted.
  ///
  /// In en, this message translates to:
  /// **'AI-assisted offer'**
  String get finterHistoryAssisted;

  /// No description provided for @finterHistoryStale.
  ///
  /// In en, this message translates to:
  /// **'This offer has changed. Refresh to see the latest version.'**
  String get finterHistoryStale;

  /// No description provided for @finterHistoryOwner.
  ///
  /// In en, this message translates to:
  /// **'Business owner'**
  String get finterHistoryOwner;

  /// No description provided for @finterHistoryManager.
  ///
  /// In en, this message translates to:
  /// **'Manager'**
  String get finterHistoryManager;

  /// No description provided for @finterHistoryCashier.
  ///
  /// In en, this message translates to:
  /// **'Till'**
  String get finterHistoryCashier;

  /// No description provided for @finterNavMore.
  ///
  /// In en, this message translates to:
  /// **'More'**
  String get finterNavMore;

  /// No description provided for @finterOfferForCustomer.
  ///
  /// In en, this message translates to:
  /// **'{alias} · {offer}'**
  String finterOfferForCustomer(String alias, String offer);

  /// No description provided for @finterOfferNextOrderDiscount.
  ///
  /// In en, this message translates to:
  /// **'{discount}% off the next order'**
  String finterOfferNextOrderDiscount(int discount);

  /// No description provided for @finterOfferSecondVisitDiscount.
  ///
  /// In en, this message translates to:
  /// **'{discount}% off the second visit'**
  String finterOfferSecondVisitDiscount(int discount);

  /// No description provided for @finterOfferTreat.
  ///
  /// In en, this message translates to:
  /// **'A {amount} treat on the next visit'**
  String finterOfferTreat(String amount);

  /// No description provided for @finterOfferTimeSlot.
  ///
  /// In en, this message translates to:
  /// **'{day} {from}–{to}'**
  String finterOfferTimeSlot(String day, String from, String to);

  /// No description provided for @finterOfferHourlyDiscount.
  ///
  /// In en, this message translates to:
  /// **'{discount}% off on {period}'**
  String finterOfferHourlyDiscount(String period, int discount);

  /// No description provided for @finterOfferAddOn.
  ///
  /// In en, this message translates to:
  /// **'Offer {product} as an add-on for {price}'**
  String finterOfferAddOn(String product, String price);

  /// No description provided for @finterOfferProductPromotion.
  ///
  /// In en, this message translates to:
  /// **'Offer a tasting or discount on {product}'**
  String finterOfferProductPromotion(String product);

  /// No description provided for @finterOfferEarlyLeave.
  ///
  /// In en, this message translates to:
  /// **'Let one team member leave early on {period}'**
  String finterOfferEarlyLeave(String period);

  /// No description provided for @finterOfferReduceProduction.
  ///
  /// In en, this message translates to:
  /// **'Reduce daily production of {product} by {units}'**
  String finterOfferReduceProduction(String product, int units);

  /// No description provided for @finterOfferDetails.
  ///
  /// In en, this message translates to:
  /// **'Details'**
  String get finterOfferDetails;

  /// No description provided for @finterOfferCalculation.
  ///
  /// In en, this message translates to:
  /// **'Calculation'**
  String get finterOfferCalculation;

  /// No description provided for @finterOfferEstimatedImpact.
  ///
  /// In en, this message translates to:
  /// **'Estimated impact'**
  String get finterOfferEstimatedImpact;

  /// No description provided for @finterBranchLoading.
  ///
  /// In en, this message translates to:
  /// **'Loading branches…'**
  String get finterBranchLoading;

  /// No description provided for @finterPickBusiness.
  ///
  /// In en, this message translates to:
  /// **'Choose a business'**
  String get finterPickBusiness;

  /// No description provided for @finterNewBusiness.
  ///
  /// In en, this message translates to:
  /// **'Create a new business'**
  String get finterNewBusiness;

  /// No description provided for @finterManageBusinesses.
  ///
  /// In en, this message translates to:
  /// **'Manage businesses'**
  String get finterManageBusinesses;

  /// No description provided for @finterSwitchBusiness.
  ///
  /// In en, this message translates to:
  /// **'Switch business'**
  String get finterSwitchBusiness;

  /// No description provided for @finterBusinessWide.
  ///
  /// In en, this message translates to:
  /// **'Business-wide'**
  String get finterBusinessWide;

  /// No description provided for @finterTodayQueueHint.
  ///
  /// In en, this message translates to:
  /// **'Review the evidence before approving an offer. An offer becomes active only after approval.'**
  String get finterTodayQueueHint;

  /// No description provided for @finterTodayWaiting.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =0{No offers waiting} =1{1 offer waiting} other{{count} offers waiting}}'**
  String finterTodayWaiting(int count);

  /// No description provided for @finterTodayShowAll.
  ///
  /// In en, this message translates to:
  /// **'Show all {count} decisions'**
  String finterTodayShowAll(int count);

  /// No description provided for @finterTodayShowFewer.
  ///
  /// In en, this message translates to:
  /// **'Show fewer decisions'**
  String get finterTodayShowFewer;

  /// No description provided for @finterTodayNoReceipts.
  ///
  /// In en, this message translates to:
  /// **'No receipts were recorded for this day.'**
  String get finterTodayNoReceipts;

  /// No description provided for @finterSalesNoReceipts.
  ///
  /// In en, this message translates to:
  /// **'No receipts were recorded for {period}.'**
  String finterSalesNoReceipts(String period);

  /// No description provided for @publicImportSignIn.
  ///
  /// In en, this message translates to:
  /// **'Sign in to import'**
  String get publicImportSignIn;

  /// No description provided for @publicImportFailed.
  ///
  /// In en, this message translates to:
  /// **'The listing could not be imported.'**
  String get publicImportFailed;

  /// No description provided for @publicImportDone.
  ///
  /// In en, this message translates to:
  /// **'Task template imported.'**
  String get publicImportDone;

  /// No description provided for @tryTaleTitle.
  ///
  /// In en, this message translates to:
  /// **'Try an example workflow'**
  String get tryTaleTitle;

  /// No description provided for @tryTaleDescription.
  ///
  /// In en, this message translates to:
  /// **'See how a workflow turns an input into a result. This example changes text to uppercase.'**
  String get tryTaleDescription;

  /// No description provided for @tryTaleName.
  ///
  /// In en, this message translates to:
  /// **'Example: Uppercase text'**
  String get tryTaleName;

  /// No description provided for @tryTaleSteps.
  ///
  /// In en, this message translates to:
  /// **'Workflow steps'**
  String get tryTaleSteps;

  /// No description provided for @tryTaleStart.
  ///
  /// In en, this message translates to:
  /// **'Start'**
  String get tryTaleStart;

  /// No description provided for @tryTaleTransform.
  ///
  /// In en, this message translates to:
  /// **'Change to uppercase'**
  String get tryTaleTransform;

  /// No description provided for @tryTaleEnd.
  ///
  /// In en, this message translates to:
  /// **'End'**
  String get tryTaleEnd;

  /// No description provided for @tryTaleInput.
  ///
  /// In en, this message translates to:
  /// **'Example input'**
  String get tryTaleInput;

  /// No description provided for @tryTaleCost.
  ///
  /// In en, this message translates to:
  /// **'0 credits. No AI provider or external connection needed.'**
  String get tryTaleCost;

  /// No description provided for @tryTaleSignIn.
  ///
  /// In en, this message translates to:
  /// **'Sign in to run'**
  String get tryTaleSignIn;

  /// No description provided for @tryTaleSaveFailed.
  ///
  /// In en, this message translates to:
  /// **'The example workflow could not be saved. Try again.'**
  String get tryTaleSaveFailed;

  /// No description provided for @tryTaleRunFailed.
  ///
  /// In en, this message translates to:
  /// **'The example run could not be confirmed. Try again.'**
  String get tryTaleRunFailed;

  /// No description provided for @taleNewBlank.
  ///
  /// In en, this message translates to:
  /// **'Create a blank workflow'**
  String get taleNewBlank;

  /// No description provided for @taleListLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not load your workflows.'**
  String get taleListLoadFailed;

  /// No description provided for @runResultOutput.
  ///
  /// In en, this message translates to:
  /// **'Output'**
  String get runResultOutput;

  /// No description provided for @runResultCopy.
  ///
  /// In en, this message translates to:
  /// **'Copy output'**
  String get runResultCopy;

  /// No description provided for @runResultCopied.
  ///
  /// In en, this message translates to:
  /// **'Output copied.'**
  String get runResultCopied;

  /// No description provided for @runResultCopyFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not copy the output.'**
  String get runResultCopyFailed;

  /// No description provided for @runResultEmpty.
  ///
  /// In en, this message translates to:
  /// **'The workflow completed without an output.'**
  String get runResultEmpty;

  /// No description provided for @runResultEdit.
  ///
  /// In en, this message translates to:
  /// **'Edit workflow'**
  String get runResultEdit;

  /// No description provided for @runResultDetails.
  ///
  /// In en, this message translates to:
  /// **'Run details'**
  String get runResultDetails;

  /// No description provided for @runResultLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not load this run.'**
  String get runResultLoadFailed;

  /// No description provided for @runResultConnectionLost.
  ///
  /// In en, this message translates to:
  /// **'The latest status is unavailable. Reconnecting…'**
  String get runResultConnectionLost;

  /// No description provided for @runResultFailedStep.
  ///
  /// In en, this message translates to:
  /// **'View failed step'**
  String get runResultFailedStep;

  /// No description provided for @runResultFailure.
  ///
  /// In en, this message translates to:
  /// **'The workflow stopped before it could finish.'**
  String get runResultFailure;

  /// No description provided for @agentResumeSaved.
  ///
  /// In en, this message translates to:
  /// **'This agent is already in your collection.'**
  String get agentResumeSaved;

  /// No description provided for @commonCancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get commonCancel;

  /// No description provided for @formDiscardTitle.
  ///
  /// In en, this message translates to:
  /// **'Discard unsaved changes?'**
  String get formDiscardTitle;

  /// No description provided for @formDiscardMessage.
  ///
  /// In en, this message translates to:
  /// **'Your changes have not been saved.'**
  String get formDiscardMessage;

  /// No description provided for @formDiscardAction.
  ///
  /// In en, this message translates to:
  /// **'Discard changes'**
  String get formDiscardAction;

  /// No description provided for @commonSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get commonSave;

  /// No description provided for @commonClose.
  ///
  /// In en, this message translates to:
  /// **'Close'**
  String get commonClose;

  /// No description provided for @apiErrorNetwork.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t reach Agent Tale. Check your connection and try again.'**
  String get apiErrorNetwork;

  /// No description provided for @apiErrorAuth.
  ///
  /// In en, this message translates to:
  /// **'Your session has ended. Sign in again.'**
  String get apiErrorAuth;

  /// No description provided for @apiErrorForbidden.
  ///
  /// In en, this message translates to:
  /// **'You don\'t have permission to do that.'**
  String get apiErrorForbidden;

  /// No description provided for @apiErrorNotFound.
  ///
  /// In en, this message translates to:
  /// **'It\'s no longer there — it may have been removed.'**
  String get apiErrorNotFound;

  /// No description provided for @apiErrorConflict.
  ///
  /// In en, this message translates to:
  /// **'It changed in the meantime. Refresh and try again.'**
  String get apiErrorConflict;

  /// No description provided for @apiErrorFull.
  ///
  /// In en, this message translates to:
  /// **'There\'s no room left.'**
  String get apiErrorFull;

  /// No description provided for @apiErrorCredits.
  ///
  /// In en, this message translates to:
  /// **'Not enough credits.'**
  String get apiErrorCredits;

  /// No description provided for @apiErrorGeneric.
  ///
  /// In en, this message translates to:
  /// **'Something went wrong. Try again.'**
  String get apiErrorGeneric;

  /// DemoDataBanner: shown above pages that render fixtures.
  ///
  /// In en, this message translates to:
  /// **'Sample data — this page is not connected to your account yet.'**
  String get demoDataBanner;

  /// No description provided for @demoDataBannerSemantics.
  ///
  /// In en, this message translates to:
  /// **'Sample data notice'**
  String get demoDataBannerSemantics;

  /// No description provided for @reflexDemoDetail.
  ///
  /// In en, this message translates to:
  /// **'Arming, editing and saving reflexes are turned off until Reflexes runs for real.'**
  String get reflexDemoDetail;

  /// No description provided for @engineDemoDetail.
  ///
  /// In en, this message translates to:
  /// **'It shows one sample agent; only the Sigil engine renders today, Character and Scene are planned.'**
  String get engineDemoDetail;

  /// No description provided for @notFoundEyebrow.
  ///
  /// In en, this message translates to:
  /// **'404'**
  String get notFoundEyebrow;

  /// No description provided for @notFoundTitle.
  ///
  /// In en, this message translates to:
  /// **'This page doesn\'t exist'**
  String get notFoundTitle;

  /// No description provided for @notFoundBody.
  ///
  /// In en, this message translates to:
  /// **'Nothing lives at {path}. The link may be old or mistyped.'**
  String notFoundBody(String path);

  /// No description provided for @notFoundHome.
  ///
  /// In en, this message translates to:
  /// **'Go to Discover'**
  String get notFoundHome;

  /// No description provided for @commonDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get commonDelete;

  /// No description provided for @commonRetry.
  ///
  /// In en, this message translates to:
  /// **'Retry'**
  String get commonRetry;

  /// No description provided for @commonBack.
  ///
  /// In en, this message translates to:
  /// **'Back'**
  String get commonBack;

  /// No description provided for @commonSend.
  ///
  /// In en, this message translates to:
  /// **'Send'**
  String get commonSend;

  /// No description provided for @commonDismiss.
  ///
  /// In en, this message translates to:
  /// **'Dismiss'**
  String get commonDismiss;

  /// No description provided for @authShowPassword.
  ///
  /// In en, this message translates to:
  /// **'Show password'**
  String get authShowPassword;

  /// No description provided for @authHidePassword.
  ///
  /// In en, this message translates to:
  /// **'Hide password'**
  String get authHidePassword;

  /// No description provided for @commonLoading.
  ///
  /// In en, this message translates to:
  /// **'Loading…'**
  String get commonLoading;

  /// No description provided for @commonSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search agents, workflows, missions…'**
  String get commonSearchHint;

  /// No description provided for @brandName.
  ///
  /// In en, this message translates to:
  /// **'AGENT TALE'**
  String get brandName;

  /// No description provided for @brandTagline.
  ///
  /// In en, this message translates to:
  /// **'AUTOMATION BRIDGE'**
  String get brandTagline;

  /// No description provided for @brandShort.
  ///
  /// In en, this message translates to:
  /// **'TALE'**
  String get brandShort;

  /// Default browser tab / document title for the app shell.
  ///
  /// In en, this message translates to:
  /// **'Agent Tale'**
  String get appTitle;

  /// Browser tab title on an agent's detail page.
  ///
  /// In en, this message translates to:
  /// **'{name} — Agent Tale'**
  String pageTitleAgentDetail(String name);

  /// Browser tab title on an agent's chat page.
  ///
  /// In en, this message translates to:
  /// **'Chat with {name} — Agent Tale'**
  String pageTitleAgentChat(String name);

  /// No description provided for @navDiscover.
  ///
  /// In en, this message translates to:
  /// **'Discover'**
  String get navDiscover;

  /// No description provided for @navCollection.
  ///
  /// In en, this message translates to:
  /// **'Collection'**
  String get navCollection;

  /// No description provided for @navCreateAgent.
  ///
  /// In en, this message translates to:
  /// **'Create Agent'**
  String get navCreateAgent;

  /// No description provided for @navCreate.
  ///
  /// In en, this message translates to:
  /// **'Create'**
  String get navCreate;

  /// No description provided for @navGuilds.
  ///
  /// In en, this message translates to:
  /// **'Guilds'**
  String get navGuilds;

  /// No description provided for @navDungeonMaster.
  ///
  /// In en, this message translates to:
  /// **'Dungeon Master'**
  String get navDungeonMaster;

  /// No description provided for @navMissions.
  ///
  /// In en, this message translates to:
  /// **'Workflows'**
  String get navMissions;

  /// No description provided for @navLegend.
  ///
  /// In en, this message translates to:
  /// **'Legend'**
  String get navLegend;

  /// No description provided for @navReflexes.
  ///
  /// In en, this message translates to:
  /// **'Reflexes'**
  String get navReflexes;

  /// No description provided for @navLore.
  ///
  /// In en, this message translates to:
  /// **'Lore'**
  String get navLore;

  /// No description provided for @navTesterSquad.
  ///
  /// In en, this message translates to:
  /// **'Tester Squad'**
  String get navTesterSquad;

  /// No description provided for @navSettings.
  ///
  /// In en, this message translates to:
  /// **'Settings'**
  String get navSettings;

  /// No description provided for @navWallet.
  ///
  /// In en, this message translates to:
  /// **'Wallet'**
  String get navWallet;

  /// No description provided for @navMore.
  ///
  /// In en, this message translates to:
  /// **'More'**
  String get navMore;

  /// No description provided for @navGroupExplore.
  ///
  /// In en, this message translates to:
  /// **'EXPLORE'**
  String get navGroupExplore;

  /// No description provided for @navGroupKnowledge.
  ///
  /// In en, this message translates to:
  /// **'LORE'**
  String get navGroupKnowledge;

  /// No description provided for @navGroupCommunity.
  ///
  /// In en, this message translates to:
  /// **'COMMUNITY'**
  String get navGroupCommunity;

  /// No description provided for @navGroupMissions.
  ///
  /// In en, this message translates to:
  /// **'Automation'**
  String get navGroupMissions;

  /// No description provided for @navGroupAccount.
  ///
  /// In en, this message translates to:
  /// **'ACCOUNT'**
  String get navGroupAccount;

  /// No description provided for @shellGuest.
  ///
  /// In en, this message translates to:
  /// **'Guest'**
  String get shellGuest;

  /// No description provided for @shellLogout.
  ///
  /// In en, this message translates to:
  /// **'Log out'**
  String get shellLogout;

  /// No description provided for @shellBrandSemantics.
  ///
  /// In en, this message translates to:
  /// **'Agent Tale — Discover'**
  String get shellBrandSemantics;

  /// No description provided for @shellSignInUp.
  ///
  /// In en, this message translates to:
  /// **'Sign In / Sign Up'**
  String get shellSignInUp;

  /// No description provided for @authSignIn.
  ///
  /// In en, this message translates to:
  /// **'Sign In'**
  String get authSignIn;

  /// No description provided for @authSignUp.
  ///
  /// In en, this message translates to:
  /// **'Sign Up'**
  String get authSignUp;

  /// No description provided for @authWelcomeTitle.
  ///
  /// In en, this message translates to:
  /// **'Welcome back'**
  String get authWelcomeTitle;

  /// No description provided for @authWelcomeBody.
  ///
  /// In en, this message translates to:
  /// **'Sign in to your Agent Tale account to continue.'**
  String get authWelcomeBody;

  /// No description provided for @authCreateTitle.
  ///
  /// In en, this message translates to:
  /// **'Create your account'**
  String get authCreateTitle;

  /// No description provided for @authCreateBody.
  ///
  /// In en, this message translates to:
  /// **'Join Agent Tale to build, share, and run AI agents.'**
  String get authCreateBody;

  /// No description provided for @authEmailLabel.
  ///
  /// In en, this message translates to:
  /// **'Email'**
  String get authEmailLabel;

  /// No description provided for @authEmailHint.
  ///
  /// In en, this message translates to:
  /// **'you@example.com'**
  String get authEmailHint;

  /// No description provided for @authPasswordLabel.
  ///
  /// In en, this message translates to:
  /// **'Password'**
  String get authPasswordLabel;

  /// No description provided for @authPasswordHint.
  ///
  /// In en, this message translates to:
  /// **'Password'**
  String get authPasswordHint;

  /// No description provided for @authFullNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Full name'**
  String get authFullNameLabel;

  /// No description provided for @authFullNameHint.
  ///
  /// In en, this message translates to:
  /// **'Your name'**
  String get authFullNameHint;

  /// No description provided for @authForgot.
  ///
  /// In en, this message translates to:
  /// **'Forgot?'**
  String get authForgot;

  /// No description provided for @authRememberMe.
  ///
  /// In en, this message translates to:
  /// **'Remember me'**
  String get authRememberMe;

  /// No description provided for @authSignInCta.
  ///
  /// In en, this message translates to:
  /// **'Sign In'**
  String get authSignInCta;

  /// No description provided for @authSignUpCta.
  ///
  /// In en, this message translates to:
  /// **'Create Account'**
  String get authSignUpCta;

  /// No description provided for @authForgotTitle.
  ///
  /// In en, this message translates to:
  /// **'Reset your password'**
  String get authForgotTitle;

  /// No description provided for @authForgotBody.
  ///
  /// In en, this message translates to:
  /// **'Enter the email tied to your account and we\'ll send you a reset link.'**
  String get authForgotBody;

  /// No description provided for @authSendLink.
  ///
  /// In en, this message translates to:
  /// **'Send Link'**
  String get authSendLink;

  /// No description provided for @authBackToSignIn.
  ///
  /// In en, this message translates to:
  /// **'Back to Sign In'**
  String get authBackToSignIn;

  /// No description provided for @authProvidersTitle.
  ///
  /// In en, this message translates to:
  /// **'Or continue with'**
  String get authProvidersTitle;

  /// No description provided for @authGoogle.
  ///
  /// In en, this message translates to:
  /// **'Continue with Google'**
  String get authGoogle;

  /// No description provided for @authMetaMask.
  ///
  /// In en, this message translates to:
  /// **'Connect with MetaMask'**
  String get authMetaMask;

  /// No description provided for @authMetaMaskMissing.
  ///
  /// In en, this message translates to:
  /// **'MetaMask not detected. Install the wallet to continue.'**
  String get authMetaMaskMissing;

  /// No description provided for @authOr.
  ///
  /// In en, this message translates to:
  /// **'or'**
  String get authOr;

  /// No description provided for @authSetUsernameTitle.
  ///
  /// In en, this message translates to:
  /// **'Choose a username'**
  String get authSetUsernameTitle;

  /// No description provided for @authSetUsernameBody.
  ///
  /// In en, this message translates to:
  /// **'Pick a display name for your Agent Tale profile. This is how others will see you.'**
  String get authSetUsernameBody;

  /// No description provided for @authUsernameLabel.
  ///
  /// In en, this message translates to:
  /// **'Username'**
  String get authUsernameLabel;

  /// No description provided for @authUsernameHint.
  ///
  /// In en, this message translates to:
  /// **'e.g. pixel_wizard'**
  String get authUsernameHint;

  /// No description provided for @authUsernameEmpty.
  ///
  /// In en, this message translates to:
  /// **'Please enter a username.'**
  String get authUsernameEmpty;

  /// No description provided for @authSaveContinue.
  ///
  /// In en, this message translates to:
  /// **'Save & Continue'**
  String get authSaveContinue;

  /// No description provided for @authErrorEmail.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid email address.'**
  String get authErrorEmail;

  /// No description provided for @authErrorPassword.
  ///
  /// In en, this message translates to:
  /// **'Enter your password.'**
  String get authErrorPassword;

  /// No description provided for @authErrorPasswordLen.
  ///
  /// In en, this message translates to:
  /// **'Password must be at least 8 characters.'**
  String get authErrorPasswordLen;

  /// No description provided for @authAgreePrefix.
  ///
  /// In en, this message translates to:
  /// **'I agree to the '**
  String get authAgreePrefix;

  /// No description provided for @authTermsLink.
  ///
  /// In en, this message translates to:
  /// **'Terms & Privacy'**
  String get authTermsLink;

  /// No description provided for @authTermsTitle.
  ///
  /// In en, this message translates to:
  /// **'Terms & Privacy'**
  String get authTermsTitle;

  /// No description provided for @authTermsAgree.
  ///
  /// In en, this message translates to:
  /// **'I Agree'**
  String get authTermsAgree;

  /// No description provided for @authTermsSection1Title.
  ///
  /// In en, this message translates to:
  /// **'1. Acceptance of Terms'**
  String get authTermsSection1Title;

  /// No description provided for @authTermsSection1Body.
  ///
  /// In en, this message translates to:
  /// **'By creating an account you agree to use Agent Tale in accordance with these terms. This is placeholder copy — replace it with your finalized legal text before launch.'**
  String get authTermsSection1Body;

  /// No description provided for @authTermsSection2Title.
  ///
  /// In en, this message translates to:
  /// **'2. Privacy & Data'**
  String get authTermsSection2Title;

  /// No description provided for @authTermsSection2Body.
  ///
  /// In en, this message translates to:
  /// **'We store the minimum data needed to run your account: your username, email, and on-chain wallet identity. This is placeholder copy — replace it with your finalized privacy policy.'**
  String get authTermsSection2Body;

  /// No description provided for @authTermsSection3Title.
  ///
  /// In en, this message translates to:
  /// **'3. On-Chain Activity'**
  String get authTermsSection3Title;

  /// No description provided for @authTermsSection3Body.
  ///
  /// In en, this message translates to:
  /// **'Credit balances and certain actions settle on the Monad testnet. Transactions are public and irreversible. This is placeholder copy — replace it with your finalized on-chain disclosure.'**
  String get authTermsSection3Body;

  /// No description provided for @walletPasswordResetSent.
  ///
  /// In en, this message translates to:
  /// **'If that email is registered, a password reset link is on its way.'**
  String get walletPasswordResetSent;

  /// No description provided for @walletEditUsername.
  ///
  /// In en, this message translates to:
  /// **'Edit username'**
  String get walletEditUsername;

  /// No description provided for @walletEditUsernameTitle.
  ///
  /// In en, this message translates to:
  /// **'Change username'**
  String get walletEditUsernameTitle;

  /// No description provided for @walletUsernameHint.
  ///
  /// In en, this message translates to:
  /// **'Username'**
  String get walletUsernameHint;

  /// No description provided for @walletUsernameEmpty.
  ///
  /// In en, this message translates to:
  /// **'Username can\'t be empty.'**
  String get walletUsernameEmpty;

  /// No description provided for @guildSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Join a community of builders, or start your own.'**
  String get guildSubtitle;

  /// No description provided for @guildSearchGuilds.
  ///
  /// In en, this message translates to:
  /// **'Search guilds…'**
  String get guildSearchGuilds;

  /// No description provided for @guildScopeAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get guildScopeAll;

  /// No description provided for @guildScopeOpen.
  ///
  /// In en, this message translates to:
  /// **'Open to join'**
  String get guildScopeOpen;

  /// No description provided for @guildScopeMine.
  ///
  /// In en, this message translates to:
  /// **'My guilds'**
  String get guildScopeMine;

  /// No description provided for @guildSortMostMembers.
  ///
  /// In en, this message translates to:
  /// **'Most members'**
  String get guildSortMostMembers;

  /// No description provided for @guildSortNewest.
  ///
  /// In en, this message translates to:
  /// **'Newest'**
  String get guildSortNewest;

  /// No description provided for @guildSortName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get guildSortName;

  /// No description provided for @guildMemberBadge.
  ///
  /// In en, this message translates to:
  /// **'Member'**
  String get guildMemberBadge;

  /// No description provided for @guildMemberCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 member} other{{count} members}}'**
  String guildMemberCount(int count);

  /// Guild card footer: agents shared into the guild.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 agent} other{{count} agents}}'**
  String guildSharedAgentCount(int count);

  /// Shared Agents section button that opens the Collection picker.
  ///
  /// In en, this message translates to:
  /// **'Add Agents'**
  String get guildAddAgents;

  /// No description provided for @guildAddAgentsTitle.
  ///
  /// In en, this message translates to:
  /// **'Add agents from your Collection'**
  String get guildAddAgentsTitle;

  /// No description provided for @guildAddAgentsBody.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =0{The guild is full.} =1{1 slot left in this guild.} other{{count} slots left in this guild.}}'**
  String guildAddAgentsBody(int count);

  /// No description provided for @guildAddAgentsSearch.
  ///
  /// In en, this message translates to:
  /// **'Search your agents…'**
  String get guildAddAgentsSearch;

  /// No description provided for @guildAddAgentsLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Your Collection could not be loaded.'**
  String get guildAddAgentsLoadFailed;

  /// No description provided for @guildAddAgentsEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'Your Collection is empty'**
  String get guildAddAgentsEmptyTitle;

  /// No description provided for @guildAddAgentsEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'Save agents from Discover, then add them to a guild.'**
  String get guildAddAgentsEmptyBody;

  /// No description provided for @guildAddAgentsBrowse.
  ///
  /// In en, this message translates to:
  /// **'Browse Discover'**
  String get guildAddAgentsBrowse;

  /// No description provided for @guildAddAgentsNoMatch.
  ///
  /// In en, this message translates to:
  /// **'No agents match “{query}”'**
  String guildAddAgentsNoMatch(String query);

  /// No description provided for @guildAddAgentsHint.
  ///
  /// In en, this message translates to:
  /// **'Pick the agents this guild should work with.'**
  String get guildAddAgentsHint;

  /// No description provided for @guildAddAgentsSelected.
  ///
  /// In en, this message translates to:
  /// **'{count} of {slots} selected'**
  String guildAddAgentsSelected(int count, int slots);

  /// No description provided for @guildAddAgentsConfirm.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =0{Add} =1{Add 1 agent} other{Add {count} agents}}'**
  String guildAddAgentsConfirm(int count);

  /// No description provided for @guildAddAgentsInGuild.
  ///
  /// In en, this message translates to:
  /// **'In guild'**
  String get guildAddAgentsInGuild;

  /// No description provided for @guildAddAgentsTile.
  ///
  /// In en, this message translates to:
  /// **'Select {name}'**
  String guildAddAgentsTile(String name);

  /// No description provided for @guildAddAgentsTileSelected.
  ///
  /// In en, this message translates to:
  /// **'{name}, selected'**
  String guildAddAgentsTileSelected(String name);

  /// No description provided for @guildAddAgentsTileInGuild.
  ///
  /// In en, this message translates to:
  /// **'{name}, already in the guild'**
  String guildAddAgentsTileInGuild(String name);

  /// Disabled Add Agents button label when no agent slot is left.
  ///
  /// In en, this message translates to:
  /// **'Guild is full'**
  String get guildAddAgentsFull;

  /// No description provided for @guildAddAgentsDone.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 agent added to the guild.} other{{count} agents added to the guild.}}'**
  String guildAddAgentsDone(int count);

  /// No description provided for @guildRemoveAgent.
  ///
  /// In en, this message translates to:
  /// **'Remove {name} from the guild'**
  String guildRemoveAgent(String name);

  /// Dungeon Master: shown above a team picked by the keyword fallback.
  ///
  /// In en, this message translates to:
  /// **'AI was unavailable, so this team was matched by keywords.'**
  String get dungeonMasterKeywordNote;

  /// No description provided for @guildEmptyCta.
  ///
  /// In en, this message translates to:
  /// **'Create the first Guild'**
  String get guildEmptyCta;

  /// No description provided for @guildNoResultsTitle.
  ///
  /// In en, this message translates to:
  /// **'No guilds match “{p0}”'**
  String guildNoResultsTitle(Object p0);

  /// No description provided for @guildNoResultsBody.
  ///
  /// In en, this message translates to:
  /// **'Try a broader term, or browse similar guilds below.'**
  String get guildNoResultsBody;

  /// No description provided for @guildScopeEmptyMineTitle.
  ///
  /// In en, this message translates to:
  /// **'You haven\'t joined a guild yet'**
  String get guildScopeEmptyMineTitle;

  /// No description provided for @guildScopeEmptyMineBody.
  ///
  /// In en, this message translates to:
  /// **'Join one from the full list, or start your own.'**
  String get guildScopeEmptyMineBody;

  /// No description provided for @guildScopeEmptyOpenTitle.
  ///
  /// In en, this message translates to:
  /// **'You\'re in every guild here'**
  String get guildScopeEmptyOpenTitle;

  /// No description provided for @guildScopeEmptyOpenBody.
  ///
  /// In en, this message translates to:
  /// **'Nothing left to join in this list — try a different search.'**
  String get guildScopeEmptyOpenBody;

  /// No description provided for @collectionEyebrow.
  ///
  /// In en, this message translates to:
  /// **'YOUR ROSTER'**
  String get collectionEyebrow;

  /// No description provided for @collectionTitle.
  ///
  /// In en, this message translates to:
  /// **'Collection'**
  String get collectionTitle;

  /// No description provided for @collectionCount.
  ///
  /// In en, this message translates to:
  /// **'{p0} agents · {p1} created by you'**
  String collectionCount(Object p0, Object p1);

  /// No description provided for @collectionSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search your collection…'**
  String get collectionSearchHint;

  /// No description provided for @collectionSourceAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get collectionSourceAll;

  /// No description provided for @collectionSourceSaved.
  ///
  /// In en, this message translates to:
  /// **'Saved'**
  String get collectionSourceSaved;

  /// No description provided for @collectionSourceMine.
  ///
  /// In en, this message translates to:
  /// **'Created by me'**
  String get collectionSourceMine;

  /// No description provided for @collectionSortLabel.
  ///
  /// In en, this message translates to:
  /// **'Sort'**
  String get collectionSortLabel;

  /// No description provided for @collectionSortRecent.
  ///
  /// In en, this message translates to:
  /// **'Recently added'**
  String get collectionSortRecent;

  /// No description provided for @collectionSortName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get collectionSortName;

  /// No description provided for @collectionSortRarity.
  ///
  /// In en, this message translates to:
  /// **'Rarity'**
  String get collectionSortRarity;

  /// No description provided for @collectionSortMostUsed.
  ///
  /// In en, this message translates to:
  /// **'Most used'**
  String get collectionSortMostUsed;

  /// No description provided for @collectionFilterArchetype.
  ///
  /// In en, this message translates to:
  /// **'Archetype'**
  String get collectionFilterArchetype;

  /// No description provided for @collectionFilterRarity.
  ///
  /// In en, this message translates to:
  /// **'Rarity'**
  String get collectionFilterRarity;

  /// No description provided for @collectionConnectTitle.
  ///
  /// In en, this message translates to:
  /// **'Sign in to see your Collection'**
  String get collectionConnectTitle;

  /// No description provided for @collectionConnectBody.
  ///
  /// In en, this message translates to:
  /// **'Your Collection is kept with your account. Sign in to see the agents you have saved.'**
  String get collectionConnectBody;

  /// No description provided for @collectionConnectCta.
  ///
  /// In en, this message translates to:
  /// **'Sign in'**
  String get collectionConnectCta;

  /// No description provided for @collectionEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'Your collection is empty'**
  String get collectionEmptyTitle;

  /// No description provided for @collectionLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Your Collection couldn\'t be loaded.'**
  String get collectionLoadFailed;

  /// No description provided for @collectionEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'Save agents you love or publish your own — they\'ll gather here as your roster.'**
  String get collectionEmptyBody;

  /// No description provided for @collectionEmptyCta.
  ///
  /// In en, this message translates to:
  /// **'Browse Discover'**
  String get collectionEmptyCta;

  /// No description provided for @collectionNoResultsTitle.
  ///
  /// In en, this message translates to:
  /// **'No agents match these filters'**
  String get collectionNoResultsTitle;

  /// No description provided for @collectionNoResultsBody.
  ///
  /// In en, this message translates to:
  /// **'Nothing in your collection matches the filters you picked. Clear them to see the full roster.'**
  String get collectionNoResultsBody;

  /// No description provided for @collectionNoResultsCta.
  ///
  /// In en, this message translates to:
  /// **'Clear filters'**
  String get collectionNoResultsCta;

  /// No description provided for @netBannerTitle.
  ///
  /// In en, this message translates to:
  /// **'Wrong network.'**
  String get netBannerTitle;

  /// No description provided for @netBannerBody.
  ///
  /// In en, this message translates to:
  /// **'Agent Tale settles credits on Monad. Switch to continue running automations.'**
  String get netBannerBody;

  /// No description provided for @netBannerCta.
  ///
  /// In en, this message translates to:
  /// **'Switch to Monad'**
  String get netBannerCta;

  /// No description provided for @netBannerSwitchFailed.
  ///
  /// In en, this message translates to:
  /// **'Network not switched. You can switch it in your wallet.'**
  String get netBannerSwitchFailed;

  /// No description provided for @settingsToolsetsTitle.
  ///
  /// In en, this message translates to:
  /// **'Toolsets'**
  String get settingsToolsetsTitle;

  /// No description provided for @settingsMcpBasesTitle.
  ///
  /// In en, this message translates to:
  /// **'MCP Bases'**
  String get settingsMcpBasesTitle;

  /// No description provided for @mcpBasesSubtitle.
  ///
  /// In en, this message translates to:
  /// **'On-prem MCP endpoints registered for your wallet — one embassy per project.'**
  String get mcpBasesSubtitle;

  /// No description provided for @mcpBasesAdd.
  ///
  /// In en, this message translates to:
  /// **'Add MCP Base'**
  String get mcpBasesAdd;

  /// No description provided for @mcpBasesEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No MCP bases yet'**
  String get mcpBasesEmptyTitle;

  /// No description provided for @mcpBasesEmptyMessage.
  ///
  /// In en, this message translates to:
  /// **'Register your project\'s on-prem MCP endpoint to make it callable from the platform.'**
  String get mcpBasesEmptyMessage;

  /// No description provided for @mcpBasesErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'Could not load MCP bases'**
  String get mcpBasesErrorTitle;

  /// No description provided for @mcpBasesErrorMessage.
  ///
  /// In en, this message translates to:
  /// **'The registry did not respond — check your connection and try again.'**
  String get mcpBasesErrorMessage;

  /// No description provided for @mcpBasesFieldName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get mcpBasesFieldName;

  /// No description provided for @mcpBasesFieldMcpUrl.
  ///
  /// In en, this message translates to:
  /// **'MCP endpoint URL (e.g. http://host:8090/mcp)'**
  String get mcpBasesFieldMcpUrl;

  /// No description provided for @mcpBasesFieldBaseUrl.
  ///
  /// In en, this message translates to:
  /// **'Base URL — optional OpenAPI fallback'**
  String get mcpBasesFieldBaseUrl;

  /// No description provided for @mcpBasesFieldAuthHeader.
  ///
  /// In en, this message translates to:
  /// **'Auth header — optional (e.g. Authorization)'**
  String get mcpBasesFieldAuthHeader;

  /// No description provided for @mcpBasesFieldAuthToken.
  ///
  /// In en, this message translates to:
  /// **'Auth token — optional, encrypted at rest'**
  String get mcpBasesFieldAuthToken;

  /// No description provided for @mcpBasesRegister.
  ///
  /// In en, this message translates to:
  /// **'Register'**
  String get mcpBasesRegister;

  /// No description provided for @mcpBasesCreated.
  ///
  /// In en, this message translates to:
  /// **'MCP base registered.'**
  String get mcpBasesCreated;

  /// No description provided for @mcpBasesCreateFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not register the base — check the fields and try again.'**
  String get mcpBasesCreateFailed;

  /// No description provided for @mcpBasesDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete MCP base?'**
  String get mcpBasesDeleteTitle;

  /// No description provided for @mcpBasesDeleteMessage.
  ///
  /// In en, this message translates to:
  /// **'This removes the registration only — your on-prem server is untouched.'**
  String get mcpBasesDeleteMessage;

  /// No description provided for @mcpBasesDeleteFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not delete the base — try again.'**
  String get mcpBasesDeleteFailed;

  /// No description provided for @mcpBasesCheck.
  ///
  /// In en, this message translates to:
  /// **'Check'**
  String get mcpBasesCheck;

  /// No description provided for @mcpBasesEdit.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get mcpBasesEdit;

  /// No description provided for @mcpBasesEditTitle.
  ///
  /// In en, this message translates to:
  /// **'Edit MCP Base'**
  String get mcpBasesEditTitle;

  /// No description provided for @mcpBasesUpdated.
  ///
  /// In en, this message translates to:
  /// **'MCP base updated.'**
  String get mcpBasesUpdated;

  /// No description provided for @mcpBasesUpdateFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not update the base — check the fields and try again.'**
  String get mcpBasesUpdateFailed;

  /// No description provided for @mcpBasesTokenKeepHint.
  ///
  /// In en, this message translates to:
  /// **'Auth token — leave empty to keep the current one'**
  String get mcpBasesTokenKeepHint;

  /// No description provided for @mcpBasesCheckFailed.
  ///
  /// In en, this message translates to:
  /// **'Liveness check failed — the base did not respond.'**
  String get mcpBasesCheckFailed;

  /// No description provided for @mcpBasesStatusOnline.
  ///
  /// In en, this message translates to:
  /// **'Online'**
  String get mcpBasesStatusOnline;

  /// No description provided for @mcpBasesStatusOffline.
  ///
  /// In en, this message translates to:
  /// **'Offline'**
  String get mcpBasesStatusOffline;

  /// No description provided for @mcpBasesStatusUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown'**
  String get mcpBasesStatusUnknown;

  /// No description provided for @mcpBasesLastChecked.
  ///
  /// In en, this message translates to:
  /// **'Last checked'**
  String get mcpBasesLastChecked;

  /// No description provided for @mcpBasesNeverChecked.
  ///
  /// In en, this message translates to:
  /// **'Never checked'**
  String get mcpBasesNeverChecked;

  /// No description provided for @mcpBasesCaseRunsTitle.
  ///
  /// In en, this message translates to:
  /// **'Case Runs'**
  String get mcpBasesCaseRunsTitle;

  /// No description provided for @mcpBasesCaseRunsNote.
  ///
  /// In en, this message translates to:
  /// **'Compare two to five registered bases and get a cross-project analysis computed for you.'**
  String get mcpBasesCaseRunsNote;

  /// No description provided for @mcpBasesCaseRunsOpen.
  ///
  /// In en, this message translates to:
  /// **'Open Case Runs →'**
  String get mcpBasesCaseRunsOpen;

  /// No description provided for @caseRunSheetTitle.
  ///
  /// In en, this message translates to:
  /// **'Case Runs'**
  String get caseRunSheetTitle;

  /// No description provided for @caseRunNotEnoughBasesTitle.
  ///
  /// In en, this message translates to:
  /// **'Two bases needed'**
  String get caseRunNotEnoughBasesTitle;

  /// No description provided for @caseRunNotEnoughBasesMessage.
  ///
  /// In en, this message translates to:
  /// **'A case compares projects against each other, so register at least two bases first.'**
  String get caseRunNotEnoughBasesMessage;

  /// No description provided for @caseRunPickCase.
  ///
  /// In en, this message translates to:
  /// **'Comparison'**
  String get caseRunPickCase;

  /// No description provided for @caseRunCase1Label.
  ///
  /// In en, this message translates to:
  /// **'Project Diff'**
  String get caseRunCase1Label;

  /// No description provided for @caseRunCase2Label.
  ///
  /// In en, this message translates to:
  /// **'Endpoint Merge → MCP'**
  String get caseRunCase2Label;

  /// No description provided for @caseRunCredits.
  ///
  /// In en, this message translates to:
  /// **'{credits} credits'**
  String caseRunCredits(int credits);

  /// No description provided for @caseRunPickBases.
  ///
  /// In en, this message translates to:
  /// **'Bases ({selected} of {max})'**
  String caseRunPickBases(int selected, int max);

  /// No description provided for @caseRunPickBasesHint.
  ///
  /// In en, this message translates to:
  /// **'Select between {min} and {max} bases.'**
  String caseRunPickBasesHint(int min, int max);

  /// No description provided for @caseRunAdvanced.
  ///
  /// In en, this message translates to:
  /// **'Advanced input'**
  String get caseRunAdvanced;

  /// No description provided for @caseRunInputHint.
  ///
  /// In en, this message translates to:
  /// **'Leave this empty and the selected bases are introspected for you. Only override it if you need to pass an exact payload.'**
  String get caseRunInputHint;

  /// No description provided for @caseRunInputField.
  ///
  /// In en, this message translates to:
  /// **'input_json override'**
  String get caseRunInputField;

  /// No description provided for @caseRunStart.
  ///
  /// In en, this message translates to:
  /// **'Run case'**
  String get caseRunStart;

  /// No description provided for @caseRunWorking.
  ///
  /// In en, this message translates to:
  /// **'Computing the comparison…'**
  String get caseRunWorking;

  /// No description provided for @caseRunWorkingHint.
  ///
  /// In en, this message translates to:
  /// **'This runs on the server and can take a minute.'**
  String get caseRunWorkingHint;

  /// No description provided for @caseRunStartFailed.
  ///
  /// In en, this message translates to:
  /// **'The case run could not be started.'**
  String get caseRunStartFailed;

  /// No description provided for @caseRunPollTimeout.
  ///
  /// In en, this message translates to:
  /// **'This run is still going. Open it again from the history when it settles.'**
  String get caseRunPollTimeout;

  /// No description provided for @caseRunLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'That run could not be loaded.'**
  String get caseRunLoadFailed;

  /// No description provided for @caseRunFailedTitle.
  ///
  /// In en, this message translates to:
  /// **'The run failed'**
  String get caseRunFailedTitle;

  /// No description provided for @caseRunFailedFallback.
  ///
  /// In en, this message translates to:
  /// **'The server did not say why.'**
  String get caseRunFailedFallback;

  /// No description provided for @caseRunNoOutputTitle.
  ///
  /// In en, this message translates to:
  /// **'Nothing to compare'**
  String get caseRunNoOutputTitle;

  /// No description provided for @caseRunNoOutputMessage.
  ///
  /// In en, this message translates to:
  /// **'The run finished without returning any comparable features.'**
  String get caseRunNoOutputMessage;

  /// No description provided for @caseRunStatusPending.
  ///
  /// In en, this message translates to:
  /// **'Queued'**
  String get caseRunStatusPending;

  /// No description provided for @caseRunStatusRunning.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get caseRunStatusRunning;

  /// No description provided for @caseRunStatusSuccess.
  ///
  /// In en, this message translates to:
  /// **'Done'**
  String get caseRunStatusSuccess;

  /// No description provided for @caseRunStatusFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get caseRunStatusFailed;

  /// No description provided for @caseRunResultTitle.
  ///
  /// In en, this message translates to:
  /// **'Case {caseNo} · run #{id}'**
  String caseRunResultTitle(int caseNo, int id);

  /// No description provided for @caseRunSectionCommon.
  ///
  /// In en, this message translates to:
  /// **'Shared by all'**
  String get caseRunSectionCommon;

  /// No description provided for @caseRunSectionCompatible.
  ///
  /// In en, this message translates to:
  /// **'Compatible'**
  String get caseRunSectionCompatible;

  /// No description provided for @caseRunSectionIncompatible.
  ///
  /// In en, this message translates to:
  /// **'Incompatible'**
  String get caseRunSectionIncompatible;

  /// No description provided for @caseRunSectionDifferent.
  ///
  /// In en, this message translates to:
  /// **'Unique to one project'**
  String get caseRunSectionDifferent;

  /// No description provided for @caseRunBridgeLabel.
  ///
  /// In en, this message translates to:
  /// **'Bridge'**
  String get caseRunBridgeLabel;

  /// No description provided for @caseRunReasonLabel.
  ///
  /// In en, this message translates to:
  /// **'Why not'**
  String get caseRunReasonLabel;

  /// No description provided for @caseRunOwnerLabel.
  ///
  /// In en, this message translates to:
  /// **'Only in'**
  String get caseRunOwnerLabel;

  /// No description provided for @caseRunMergedEndpoints.
  ///
  /// In en, this message translates to:
  /// **'Merged endpoints ({count})'**
  String caseRunMergedEndpoints(int count);

  /// No description provided for @caseRunEndpointSources.
  ///
  /// In en, this message translates to:
  /// **'sources: {sources}'**
  String caseRunEndpointSources(String sources);

  /// No description provided for @caseRunEndpointAuth.
  ///
  /// In en, this message translates to:
  /// **'auth: {auth}'**
  String caseRunEndpointAuth(String auth);

  /// No description provided for @caseRunOpportunities.
  ///
  /// In en, this message translates to:
  /// **'Toolset opportunities ({count})'**
  String caseRunOpportunities(int count);

  /// No description provided for @caseRunEstTools.
  ///
  /// In en, this message translates to:
  /// **'~{count} tools'**
  String caseRunEstTools(int count);

  /// No description provided for @caseRunCovers.
  ///
  /// In en, this message translates to:
  /// **'Covers'**
  String get caseRunCovers;

  /// No description provided for @caseRunCreateToolSet.
  ///
  /// In en, this message translates to:
  /// **'Create ToolSet'**
  String get caseRunCreateToolSet;

  /// No description provided for @caseRunAttest.
  ///
  /// In en, this message translates to:
  /// **'Attest on-chain'**
  String get caseRunAttest;

  /// No description provided for @caseRunAttested.
  ///
  /// In en, this message translates to:
  /// **'Attested'**
  String get caseRunAttested;

  /// No description provided for @caseRunAttestNotConfigured.
  ///
  /// In en, this message translates to:
  /// **'On-chain attestation isn\'t enabled on this deployment.'**
  String get caseRunAttestNotConfigured;

  /// No description provided for @caseRunAttestFailed.
  ///
  /// In en, this message translates to:
  /// **'The attestation could not be completed.'**
  String get caseRunAttestFailed;

  /// No description provided for @caseRunHistoryTitle.
  ///
  /// In en, this message translates to:
  /// **'Past runs'**
  String get caseRunHistoryTitle;

  /// No description provided for @caseRunHistoryEmpty.
  ///
  /// In en, this message translates to:
  /// **'No case runs yet.'**
  String get caseRunHistoryEmpty;

  /// No description provided for @caseRunHistoryError.
  ///
  /// In en, this message translates to:
  /// **'The run history could not be loaded.'**
  String get caseRunHistoryError;

  /// No description provided for @caseRunHistoryRow.
  ///
  /// In en, this message translates to:
  /// **'Case {caseNo} · {bases} bases · {credits} credits'**
  String caseRunHistoryRow(int caseNo, int bases, int credits);

  /// No description provided for @caseRunNewRun.
  ///
  /// In en, this message translates to:
  /// **'New run'**
  String get caseRunNewRun;

  /// No description provided for @mcpBaseRunnerLive.
  ///
  /// In en, this message translates to:
  /// **'Runner connected'**
  String get mcpBaseRunnerLive;

  /// No description provided for @mcpBaseRunnerStale.
  ///
  /// In en, this message translates to:
  /// **'Runner stale'**
  String get mcpBaseRunnerStale;

  /// No description provided for @mcpBaseRunnerOff.
  ///
  /// In en, this message translates to:
  /// **'No runner'**
  String get mcpBaseRunnerOff;

  /// No description provided for @mcpBaseRunnerApprovalNote.
  ///
  /// In en, this message translates to:
  /// **'Local runs are approved on the operator\'s terminal (TUI) before they ever reach here — this page is read-only for reports.'**
  String get mcpBaseRunnerApprovalNote;

  /// No description provided for @mcpBasesReports.
  ///
  /// In en, this message translates to:
  /// **'Reports'**
  String get mcpBasesReports;

  /// No description provided for @mcpBasesAssignments.
  ///
  /// In en, this message translates to:
  /// **'Assignments'**
  String get mcpBasesAssignments;

  /// No description provided for @mcpBasesTools.
  ///
  /// In en, this message translates to:
  /// **'Tools'**
  String get mcpBasesTools;

  /// No description provided for @mcpBasesCrossLinkNote.
  ///
  /// In en, this message translates to:
  /// **'Looking to import an OpenAPI spec or MCP server as a callable toolset instead? That\'s a different registry.'**
  String get mcpBasesCrossLinkNote;

  /// No description provided for @mcpBasesCrossLinkAction.
  ///
  /// In en, this message translates to:
  /// **'Go to MCP Bridge →'**
  String get mcpBasesCrossLinkAction;

  /// No description provided for @mcpBaseToolsTitle.
  ///
  /// In en, this message translates to:
  /// **'Tools — {baseName}'**
  String mcpBaseToolsTitle(String baseName);

  /// No description provided for @mcpBaseToolsEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No tools reported'**
  String get mcpBaseToolsEmptyTitle;

  /// No description provided for @mcpBaseToolsEmptyMessage.
  ///
  /// In en, this message translates to:
  /// **'This base\'s MCP endpoint returned an empty tool list.'**
  String get mcpBaseToolsEmptyMessage;

  /// No description provided for @mcpBaseToolsErrorMessage.
  ///
  /// In en, this message translates to:
  /// **'Could not load tools — check the base\'s mcp_url and try again.'**
  String get mcpBaseToolsErrorMessage;

  /// No description provided for @mcpBaseToolCallTitle.
  ///
  /// In en, this message translates to:
  /// **'Call {toolName}'**
  String mcpBaseToolCallTitle(String toolName);

  /// No description provided for @mcpBaseToolCallSubmit.
  ///
  /// In en, this message translates to:
  /// **'Call tool'**
  String get mcpBaseToolCallSubmit;

  /// No description provided for @mcpBaseToolCallNoArguments.
  ///
  /// In en, this message translates to:
  /// **'This tool takes no arguments.'**
  String get mcpBaseToolCallNoArguments;

  /// No description provided for @mcpBaseToolCallResultTitle.
  ///
  /// In en, this message translates to:
  /// **'Result'**
  String get mcpBaseToolCallResultTitle;

  /// No description provided for @mcpBaseToolCallResultError.
  ///
  /// In en, this message translates to:
  /// **'The tool reported an error'**
  String get mcpBaseToolCallResultError;

  /// No description provided for @mcpBaseToolCallErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'Tool call failed — check the base\'s connection and try again.'**
  String get mcpBaseToolCallErrorTitle;

  /// No description provided for @mcpBaseReportsTitle.
  ///
  /// In en, this message translates to:
  /// **'Reports — {baseName}'**
  String mcpBaseReportsTitle(String baseName);

  /// No description provided for @mcpBaseReportsEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No delivered reports yet'**
  String get mcpBaseReportsEmptyTitle;

  /// No description provided for @mcpBaseReportsEmptyMessage.
  ///
  /// In en, this message translates to:
  /// **'A report appears here once the embassy\'s operator approves it locally and it reaches the platform.'**
  String get mcpBaseReportsEmptyMessage;

  /// No description provided for @mcpBaseReportsErrorMessage.
  ///
  /// In en, this message translates to:
  /// **'Could not load reports — check your connection and try again.'**
  String get mcpBaseReportsErrorMessage;

  /// No description provided for @mcpBaseReportDetailTitle.
  ///
  /// In en, this message translates to:
  /// **'Report #{id}'**
  String mcpBaseReportDetailTitle(int id);

  /// No description provided for @mcpBaseReportStatusSuccess.
  ///
  /// In en, this message translates to:
  /// **'Success'**
  String get mcpBaseReportStatusSuccess;

  /// No description provided for @mcpBaseReportStatusFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get mcpBaseReportStatusFailed;

  /// No description provided for @mcpBaseReportApprovedBy.
  ///
  /// In en, this message translates to:
  /// **'Approved by'**
  String get mcpBaseReportApprovedBy;

  /// No description provided for @mcpBaseReportReceived.
  ///
  /// In en, this message translates to:
  /// **'Received'**
  String get mcpBaseReportReceived;

  /// No description provided for @mcpBaseReportSummary.
  ///
  /// In en, this message translates to:
  /// **'Summary'**
  String get mcpBaseReportSummary;

  /// No description provided for @mcpBaseReportToolCalls.
  ///
  /// In en, this message translates to:
  /// **'Tool calls ({count})'**
  String mcpBaseReportToolCalls(int count);

  /// No description provided for @mcpBaseReportNoToolCalls.
  ///
  /// In en, this message translates to:
  /// **'The model produced its summary without calling any tool.'**
  String get mcpBaseReportNoToolCalls;

  /// No description provided for @mcpBaseAssignmentsTitle.
  ///
  /// In en, this message translates to:
  /// **'Assignments — {baseName}'**
  String mcpBaseAssignmentsTitle(String baseName);

  /// No description provided for @mcpBaseAssignmentsEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No agents assigned'**
  String get mcpBaseAssignmentsEmptyTitle;

  /// No description provided for @mcpBaseAssignmentsEmptyMessage.
  ///
  /// In en, this message translates to:
  /// **'Bind an agent to this base so its runner knows what to execute locally.'**
  String get mcpBaseAssignmentsEmptyMessage;

  /// No description provided for @mcpBaseAssignmentsErrorMessage.
  ///
  /// In en, this message translates to:
  /// **'Could not load assignments — check your connection and try again.'**
  String get mcpBaseAssignmentsErrorMessage;

  /// No description provided for @mcpBaseAssignmentAdd.
  ///
  /// In en, this message translates to:
  /// **'Assign agent'**
  String get mcpBaseAssignmentAdd;

  /// No description provided for @mcpBaseAssignmentFieldAgentId.
  ///
  /// In en, this message translates to:
  /// **'Agent ID — the numeric id from your Library'**
  String get mcpBaseAssignmentFieldAgentId;

  /// No description provided for @mcpBaseAssignmentFieldSchedule.
  ///
  /// In en, this message translates to:
  /// **'Schedule (cron)'**
  String get mcpBaseAssignmentFieldSchedule;

  /// No description provided for @mcpBaseAssignmentFieldScheduleHint.
  ///
  /// In en, this message translates to:
  /// **'e.g. 0 9 * * * — leave empty for manual trigger only'**
  String get mcpBaseAssignmentFieldScheduleHint;

  /// No description provided for @mcpBaseAssignmentCreated.
  ///
  /// In en, this message translates to:
  /// **'Agent assigned.'**
  String get mcpBaseAssignmentCreated;

  /// No description provided for @mcpBaseAssignmentCreateFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not create the assignment — check the agent id and try again.'**
  String get mcpBaseAssignmentCreateFailed;

  /// No description provided for @mcpBaseAssignmentRemoveTitle.
  ///
  /// In en, this message translates to:
  /// **'Remove assignment?'**
  String get mcpBaseAssignmentRemoveTitle;

  /// No description provided for @mcpBaseAssignmentRemoveMessage.
  ///
  /// In en, this message translates to:
  /// **'This only stops future runs — past reports are untouched.'**
  String get mcpBaseAssignmentRemoveMessage;

  /// No description provided for @mcpBaseAssignmentRemoveFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not remove the assignment — try again.'**
  String get mcpBaseAssignmentRemoveFailed;

  /// No description provided for @mcpBaseAssignmentEnabled.
  ///
  /// In en, this message translates to:
  /// **'Enabled'**
  String get mcpBaseAssignmentEnabled;

  /// No description provided for @mcpBaseAssignmentDisabled.
  ///
  /// In en, this message translates to:
  /// **'Disabled'**
  String get mcpBaseAssignmentDisabled;

  /// No description provided for @mcpBaseAssignmentManual.
  ///
  /// In en, this message translates to:
  /// **'Manual trigger only'**
  String get mcpBaseAssignmentManual;

  /// No description provided for @mcpBaseAssignmentPromptVersion.
  ///
  /// In en, this message translates to:
  /// **'prompt v{version}'**
  String mcpBaseAssignmentPromptVersion(int version);

  /// No description provided for @notifTitle.
  ///
  /// In en, this message translates to:
  /// **'Notifications'**
  String get notifTitle;

  /// No description provided for @notifMarkAllRead.
  ///
  /// In en, this message translates to:
  /// **'Mark all read'**
  String get notifMarkAllRead;

  /// No description provided for @notifClearAll.
  ///
  /// In en, this message translates to:
  /// **'Clear all'**
  String get notifClearAll;

  /// No description provided for @notifClear.
  ///
  /// In en, this message translates to:
  /// **'Clear notification'**
  String get notifClear;

  /// No description provided for @notifClearFailed.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t clear it. Try again.'**
  String get notifClearFailed;

  /// No description provided for @notifPushOffer.
  ///
  /// In en, this message translates to:
  /// **'Get notifications on this device'**
  String get notifPushOffer;

  /// No description provided for @notifConnectPrompt.
  ///
  /// In en, this message translates to:
  /// **'Sign in to see notifications.'**
  String get notifConnectPrompt;

  /// No description provided for @notifCaughtUp.
  ///
  /// In en, this message translates to:
  /// **'You\'re all caught up.'**
  String get notifCaughtUp;

  /// No description provided for @notifTimeNow.
  ///
  /// In en, this message translates to:
  /// **'just now'**
  String get notifTimeNow;

  /// No description provided for @notifTimeMinutes.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 minute ago} other{{count} minutes ago}}'**
  String notifTimeMinutes(int count);

  /// No description provided for @notifTimeHours.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 hour ago} other{{count} hours ago}}'**
  String notifTimeHours(int count);

  /// No description provided for @notifTimeDays.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 day ago} other{{count} days ago}}'**
  String notifTimeDays(int count);

  /// No description provided for @notifTimeMonths.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 month ago} other{{count} months ago}}'**
  String notifTimeMonths(int count);

  /// No description provided for @notifTimeYears.
  ///
  /// In en, this message translates to:
  /// **'{count}y ago'**
  String notifTimeYears(int count);

  /// No description provided for @notifLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Notifications couldn\'t be loaded.'**
  String get notifLoadFailed;

  /// Accessible name and hover tooltip for the topbar bell button that opens the notifications panel.
  ///
  /// In en, this message translates to:
  /// **'Open notifications'**
  String get notifOpenSemantics;

  /// Accessible name and tooltip of the topbar bell when there are unread notifications; count is the exact unread total.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{Open notifications, 1 unread} other{Open notifications, {count} unread}}'**
  String notifOpenSemanticsUnread(int count);

  /// Bell badge text when more than nine notifications are unread.
  ///
  /// In en, this message translates to:
  /// **'9+'**
  String get notifUnreadBadgeOverflow;

  /// Button on an approval notification in the notifications panel: approves the waiting Legend run.
  ///
  /// In en, this message translates to:
  /// **'Approve'**
  String get notifActionApprove;

  /// Button on an approval notification in the notifications panel: rejects the waiting Legend run.
  ///
  /// In en, this message translates to:
  /// **'Reject'**
  String get notifActionReject;

  /// Label shown instead of the buttons once an approval notification was approved (from anywhere).
  ///
  /// In en, this message translates to:
  /// **'Approved'**
  String get notifResolvedApproved;

  /// Label shown instead of the buttons once an approval notification was rejected.
  ///
  /// In en, this message translates to:
  /// **'Rejected'**
  String get notifResolvedRejected;

  /// Label on an approval notification whose run ended without a decision (timed out or failed).
  ///
  /// In en, this message translates to:
  /// **'No longer waiting'**
  String get notifResolvedExpired;

  /// Snackbar when approving/rejecting from the notifications panel failed.
  ///
  /// In en, this message translates to:
  /// **'That didn\'t go through. Open the run to decide there.'**
  String get notifActionFailed;

  /// Snackbar when the approval was already decided elsewhere before the button was pressed.
  ///
  /// In en, this message translates to:
  /// **'This was already decided.'**
  String get notifActionAlreadyDecided;

  /// Snackbar when the server refuses a panel approval because the Settings toggle is off.
  ///
  /// In en, this message translates to:
  /// **'Approving from the panel is turned off in Settings.'**
  String get notifActionPanelOff;

  /// Settings → Notifications toggle: show Approve/Reject on approval notifications.
  ///
  /// In en, this message translates to:
  /// **'Approve from the panel'**
  String get settingsNotifApprovePanelTitle;

  /// Subtitle of the approve-from-the-panel toggle in Settings → Notifications.
  ///
  /// In en, this message translates to:
  /// **'Approve or reject a waiting run right from the notification. Off: open the run to decide.'**
  String get settingsNotifApprovePanelDesc;

  /// Settings → Notifications: section label for OS/browser push notifications.
  ///
  /// In en, this message translates to:
  /// **'Browser notifications'**
  String get settingsPushSection;

  /// Title of the row that turns browser push notifications on or off for this browser.
  ///
  /// In en, this message translates to:
  /// **'Notifications on this device'**
  String get settingsPushTitle;

  /// Browser push row subtitle while it is off on this device.
  ///
  /// In en, this message translates to:
  /// **'Get a system notification when something needs you, even with the tab closed.'**
  String get settingsPushDescOff;

  /// Browser push row subtitle while it is on for this device.
  ///
  /// In en, this message translates to:
  /// **'On for this browser. Notifications arrive even when the tab is closed. If you do not see them, allow notifications for this browser in your computer\'s settings.'**
  String get settingsPushDescOn;

  /// Browser push row subtitle while the state is being read.
  ///
  /// In en, this message translates to:
  /// **'Checking this browser…'**
  String get settingsPushDescLoading;

  /// Browser push row subtitle when the browser has no push support (or the page is not secure).
  ///
  /// In en, this message translates to:
  /// **'This browser can\'t show system notifications here.'**
  String get settingsPushDescUnsupported;

  /// Browser push row subtitle when the user blocked notification permission.
  ///
  /// In en, this message translates to:
  /// **'Notifications are blocked for this site. Allow them in your browser\'s site settings, then come back.'**
  String get settingsPushDescBlocked;

  /// Browser push row subtitle after subscribing or saving the subscription failed.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t turn notifications on. Try again.'**
  String get settingsPushFailed;

  /// Button that asks the browser for notification permission and subscribes this device.
  ///
  /// In en, this message translates to:
  /// **'Turn on'**
  String get settingsPushEnable;

  /// Button that unsubscribes this device from browser notifications.
  ///
  /// In en, this message translates to:
  /// **'Turn off'**
  String get settingsPushDisable;

  /// Lede above the per-category browser push choices.
  ///
  /// In en, this message translates to:
  /// **'Which notifications also reach this device when the tab is closed.'**
  String get settingsPushCategoryHint;

  /// Per-category browser push choice: only high-priority notifications (the default).
  ///
  /// In en, this message translates to:
  /// **'Urgent only'**
  String get settingsPushModeUrgent;

  /// Per-category browser push choice: every notification in the category.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get settingsPushModeAll;

  /// Per-category browser push choice: none.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get settingsPushModeOff;

  /// Accessible name of a per-category browser push select.
  ///
  /// In en, this message translates to:
  /// **'Browser notifications for {category}'**
  String settingsPushModeSemantics(String category);

  /// Accessible name and hover tooltip for the topbar theme toggle while the dark theme is active.
  ///
  /// In en, this message translates to:
  /// **'Switch to light theme'**
  String get themeToggleToLight;

  /// Accessible name and hover tooltip for the topbar theme toggle while the light theme is active.
  ///
  /// In en, this message translates to:
  /// **'Switch to dark theme'**
  String get themeToggleToDark;

  /// Accessible name for the topbar credit balance chip, which navigates to the wallet.
  ///
  /// In en, this message translates to:
  /// **'Credits'**
  String get creditsSemantics;

  /// No description provided for @guildChooseEmblem.
  ///
  /// In en, this message translates to:
  /// **'Choose an emblem'**
  String get guildChooseEmblem;

  /// No description provided for @guildEmblemSemantic.
  ///
  /// In en, this message translates to:
  /// **'Emblem {p0}'**
  String guildEmblemSemantic(Object p0);

  /// No description provided for @guildNameRequired.
  ///
  /// In en, this message translates to:
  /// **'Give your guild a name first'**
  String get guildNameRequired;

  /// No description provided for @guildCreateError.
  ///
  /// In en, this message translates to:
  /// **'Could not create the guild. Try again.'**
  String get guildCreateError;

  /// No description provided for @guildTitle.
  ///
  /// In en, this message translates to:
  /// **'Guilds'**
  String get guildTitle;

  /// No description provided for @guildCreateTitle.
  ///
  /// In en, this message translates to:
  /// **'Create a Guild'**
  String get guildCreateTitle;

  /// No description provided for @guildCreateSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Rally a team around a shared automation goal.'**
  String get guildCreateSubtitle;

  /// No description provided for @guildFieldEmblem.
  ///
  /// In en, this message translates to:
  /// **'EMBLEM'**
  String get guildFieldEmblem;

  /// No description provided for @guildChooseGlyph.
  ///
  /// In en, this message translates to:
  /// **'Choose glyph'**
  String get guildChooseGlyph;

  /// No description provided for @guildFieldName.
  ///
  /// In en, this message translates to:
  /// **'GUILD NAME'**
  String get guildFieldName;

  /// No description provided for @guildNamePlaceholder.
  ///
  /// In en, this message translates to:
  /// **'The Backend Brigade'**
  String get guildNamePlaceholder;

  /// No description provided for @guildFieldPurpose.
  ///
  /// In en, this message translates to:
  /// **'PURPOSE'**
  String get guildFieldPurpose;

  /// No description provided for @guildPurposePlaceholder.
  ///
  /// In en, this message translates to:
  /// **'What does this guild build together?'**
  String get guildPurposePlaceholder;

  /// No description provided for @guildFieldSharedAgentSlots.
  ///
  /// In en, this message translates to:
  /// **'SHARED AGENT SLOTS'**
  String get guildFieldSharedAgentSlots;

  /// No description provided for @guildSharedAgentSlotsHint.
  ///
  /// In en, this message translates to:
  /// **'Agents that can be shared in'**
  String get guildSharedAgentSlotsHint;

  /// No description provided for @guildFieldMemberSlots.
  ///
  /// In en, this message translates to:
  /// **'MEMBER SLOTS'**
  String get guildFieldMemberSlots;

  /// No description provided for @guildMemberSlotsHint.
  ///
  /// In en, this message translates to:
  /// **'People that can join'**
  String get guildMemberSlotsHint;

  /// No description provided for @guildCapacityDecrease.
  ///
  /// In en, this message translates to:
  /// **'Decrease {field}'**
  String guildCapacityDecrease(String field);

  /// No description provided for @guildCapacityIncrease.
  ///
  /// In en, this message translates to:
  /// **'Increase {field}'**
  String guildCapacityIncrease(String field);

  /// No description provided for @guildCapacityEdit.
  ///
  /// In en, this message translates to:
  /// **'Edit capacity'**
  String get guildCapacityEdit;

  /// No description provided for @guildCapacityDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Guild capacity'**
  String get guildCapacityDialogTitle;

  /// No description provided for @guildCapacityDialogBody.
  ///
  /// In en, this message translates to:
  /// **'Limits can never drop below what the guild already holds.'**
  String get guildCapacityDialogBody;

  /// No description provided for @guildCapacitySaved.
  ///
  /// In en, this message translates to:
  /// **'Guild capacity updated.'**
  String get guildCapacitySaved;

  /// No description provided for @guildPublicTitle.
  ///
  /// In en, this message translates to:
  /// **'Public guild'**
  String get guildPublicTitle;

  /// No description provided for @guildPublicSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Anyone can discover and request to join'**
  String get guildPublicSubtitle;

  /// No description provided for @guildFounding.
  ///
  /// In en, this message translates to:
  /// **'Founding…'**
  String get guildFounding;

  /// No description provided for @guildFound.
  ///
  /// In en, this message translates to:
  /// **'Found Guild'**
  String get guildFound;

  /// No description provided for @guildJoinAuthPrompt.
  ///
  /// In en, this message translates to:
  /// **'Sign in to join a guild'**
  String get guildJoinAuthPrompt;

  /// No description provided for @guildConnect.
  ///
  /// In en, this message translates to:
  /// **'Connect'**
  String get guildConnect;

  /// No description provided for @guildDetailErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'Could not load this guild'**
  String get guildDetailErrorTitle;

  /// No description provided for @guildErrorBody.
  ///
  /// In en, this message translates to:
  /// **'The guild registry did not respond. Try again.'**
  String get guildErrorBody;

  /// No description provided for @guildDefaultDescription.
  ///
  /// In en, this message translates to:
  /// **'A guild of automation builders.'**
  String get guildDefaultDescription;

  /// No description provided for @guildRoundTable.
  ///
  /// In en, this message translates to:
  /// **'Round Table'**
  String get guildRoundTable;

  /// No description provided for @guildJoined.
  ///
  /// In en, this message translates to:
  /// **'Joined'**
  String get guildJoined;

  /// No description provided for @guildJoin.
  ///
  /// In en, this message translates to:
  /// **'Join Guild'**
  String get guildJoin;

  /// No description provided for @guildStatSynergy.
  ///
  /// In en, this message translates to:
  /// **'Synergy score'**
  String get guildStatSynergy;

  /// No description provided for @guildSectionSharedAgents.
  ///
  /// In en, this message translates to:
  /// **'SHARED AGENTS'**
  String get guildSectionSharedAgents;

  /// No description provided for @guildNoSharedTitle.
  ///
  /// In en, this message translates to:
  /// **'No shared agents yet'**
  String get guildNoSharedTitle;

  /// No description provided for @guildNoSharedBody.
  ///
  /// In en, this message translates to:
  /// **'Members add agents from their Collection.'**
  String get guildNoSharedBody;

  /// No description provided for @guildAgentSemantic.
  ///
  /// In en, this message translates to:
  /// **'Agent {p0}'**
  String guildAgentSemantic(Object p0);

  /// No description provided for @guildSectionMembers.
  ///
  /// In en, this message translates to:
  /// **'MEMBERS'**
  String get guildSectionMembers;

  /// No description provided for @guildNoMembersTitle.
  ///
  /// In en, this message translates to:
  /// **'No members yet'**
  String get guildNoMembersTitle;

  /// No description provided for @guildNoMembersBody.
  ///
  /// In en, this message translates to:
  /// **'Join as a member to be the first on the roster.'**
  String get guildNoMembersBody;

  /// No description provided for @guildRoleMember.
  ///
  /// In en, this message translates to:
  /// **'Member'**
  String get guildRoleMember;

  /// No description provided for @guildMemberJoined.
  ///
  /// In en, this message translates to:
  /// **'Member'**
  String get guildMemberJoined;

  /// No description provided for @guildMemberJoin.
  ///
  /// In en, this message translates to:
  /// **'Join as Member'**
  String get guildMemberJoin;

  /// No description provided for @guildInvite.
  ///
  /// In en, this message translates to:
  /// **'Invite'**
  String get guildInvite;

  /// No description provided for @guildInviteDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Invite people'**
  String get guildInviteDialogTitle;

  /// No description provided for @guildInviteDialogBody.
  ///
  /// In en, this message translates to:
  /// **'Anyone with this link or code can join as a member. Copy it now: it is shown only once.'**
  String get guildInviteDialogBody;

  /// No description provided for @guildInviteValidUntil.
  ///
  /// In en, this message translates to:
  /// **'Valid until {date}.'**
  String guildInviteValidUntil(Object date);

  /// No description provided for @guildInviteLinkLabel.
  ///
  /// In en, this message translates to:
  /// **'LINK'**
  String get guildInviteLinkLabel;

  /// No description provided for @guildInviteCodeLabel.
  ///
  /// In en, this message translates to:
  /// **'CODE'**
  String get guildInviteCodeLabel;

  /// No description provided for @guildInviteCopy.
  ///
  /// In en, this message translates to:
  /// **'Copy'**
  String get guildInviteCopy;

  /// No description provided for @guildInviteCopied.
  ///
  /// In en, this message translates to:
  /// **'Copied.'**
  String get guildInviteCopied;

  /// No description provided for @guildInviteRevoke.
  ///
  /// In en, this message translates to:
  /// **'Revoke all links'**
  String get guildInviteRevoke;

  /// No description provided for @guildInviteRevoked.
  ///
  /// In en, this message translates to:
  /// **'Every invite link for this guild was revoked.'**
  String get guildInviteRevoked;

  /// No description provided for @guildInviteCreateFailed.
  ///
  /// In en, this message translates to:
  /// **'The invite wasn\'t created.'**
  String get guildInviteCreateFailed;

  /// No description provided for @guildJoinWithCode.
  ///
  /// In en, this message translates to:
  /// **'Join with code'**
  String get guildJoinWithCode;

  /// No description provided for @guildJoinCodeTitle.
  ///
  /// In en, this message translates to:
  /// **'Join with a code'**
  String get guildJoinCodeTitle;

  /// No description provided for @guildJoinCodeBody.
  ///
  /// In en, this message translates to:
  /// **'Paste the invite code or link you were given.'**
  String get guildJoinCodeBody;

  /// No description provided for @guildJoinCodeHint.
  ///
  /// In en, this message translates to:
  /// **'Code or link'**
  String get guildJoinCodeHint;

  /// No description provided for @guildJoinCodeInvalid.
  ///
  /// In en, this message translates to:
  /// **'That doesn\'t look like an invite code.'**
  String get guildJoinCodeInvalid;

  /// No description provided for @guildJoinCodeContinue.
  ///
  /// In en, this message translates to:
  /// **'Continue'**
  String get guildJoinCodeContinue;

  /// No description provided for @guildInviteEyebrow.
  ///
  /// In en, this message translates to:
  /// **'GUILD INVITE'**
  String get guildInviteEyebrow;

  /// No description provided for @guildInviteTitle.
  ///
  /// In en, this message translates to:
  /// **'Join {name}'**
  String guildInviteTitle(Object name);

  /// No description provided for @guildInviteBody.
  ///
  /// In en, this message translates to:
  /// **'You join as a member. None of your agents are shared unless you choose to share one later.'**
  String get guildInviteBody;

  /// No description provided for @guildInviteJoinCta.
  ///
  /// In en, this message translates to:
  /// **'Join guild'**
  String get guildInviteJoinCta;

  /// No description provided for @guildInviteJoinedToast.
  ///
  /// In en, this message translates to:
  /// **'You\'re a member of {name}.'**
  String guildInviteJoinedToast(Object name);

  /// No description provided for @guildInviteUnusableTitle.
  ///
  /// In en, this message translates to:
  /// **'This invite can\'t be used.'**
  String get guildInviteUnusableTitle;

  /// No description provided for @guildInviteBackToGuilds.
  ///
  /// In en, this message translates to:
  /// **'Back to Guilds'**
  String get guildInviteBackToGuilds;

  /// No description provided for @guildMemberSemantic.
  ///
  /// In en, this message translates to:
  /// **'Member {p0}'**
  String guildMemberSemantic(Object p0);

  /// No description provided for @guildRoomAuthPrompt.
  ///
  /// In en, this message translates to:
  /// **'Sign in to talk to the guild'**
  String get guildRoomAuthPrompt;

  /// No description provided for @guildRoomNoResponse.
  ///
  /// In en, this message translates to:
  /// **'The Round Table did not respond — try again in a moment.'**
  String get guildRoomNoResponse;

  /// No description provided for @guildRoomEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No agents in this guild yet'**
  String get guildRoomEmptyTitle;

  /// No description provided for @guildRoomEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'The Round Table opens once the guild has member agents.'**
  String get guildRoomEmptyBody;

  /// No description provided for @guildRoleSystem.
  ///
  /// In en, this message translates to:
  /// **'System'**
  String get guildRoleSystem;

  /// No description provided for @guildRoomHint.
  ///
  /// In en, this message translates to:
  /// **'Ask the team a question, or set a goal — the right agents will weigh in.'**
  String get guildRoomHint;

  /// No description provided for @guildRoomHeaderTitle.
  ///
  /// In en, this message translates to:
  /// **'{p0} · Round Table'**
  String guildRoomHeaderTitle(Object p0);

  /// No description provided for @guildRoomDirectAt.
  ///
  /// In en, this message translates to:
  /// **'DIRECT AT'**
  String get guildRoomDirectAt;

  /// No description provided for @guildRoomInputHint.
  ///
  /// In en, this message translates to:
  /// **'Message the Round Table…'**
  String get guildRoomInputHint;

  /// No description provided for @guildRoomThinkingHint.
  ///
  /// In en, this message translates to:
  /// **'The Round Table is thinking…'**
  String get guildRoomThinkingHint;

  /// No description provided for @guildCreateAuthPrompt.
  ///
  /// In en, this message translates to:
  /// **'Sign in to create a guild'**
  String get guildCreateAuthPrompt;

  /// No description provided for @guildEyebrow.
  ///
  /// In en, this message translates to:
  /// **'TEAMS & COMMUNITIES'**
  String get guildEyebrow;

  /// No description provided for @guildCreate.
  ///
  /// In en, this message translates to:
  /// **'Create Guild'**
  String get guildCreate;

  /// No description provided for @guildSearchPlaceholder.
  ///
  /// In en, this message translates to:
  /// **'Search guilds by name or description…'**
  String get guildSearchPlaceholder;

  /// No description provided for @guildSemantic.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{Guild {name}, 1 member} other{Guild {name}, {count} members}}'**
  String guildSemantic(String name, int count);

  /// No description provided for @guildMembersAgents.
  ///
  /// In en, this message translates to:
  /// **'{p0} members · {p1} agents'**
  String guildMembersAgents(Object p0, Object p1);

  /// No description provided for @guildOpen.
  ///
  /// In en, this message translates to:
  /// **'Open'**
  String get guildOpen;

  /// No description provided for @legendSaveFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not save the workflow.'**
  String get legendSaveFailed;

  /// No description provided for @legendConflictTitle.
  ///
  /// In en, this message translates to:
  /// **'This Tale changed elsewhere'**
  String get legendConflictTitle;

  /// No description provided for @legendConflictBody.
  ///
  /// In en, this message translates to:
  /// **'A newer version was saved in another tab or by someone else. Keep your canvas and overwrite it, or load the newer version and drop your changes?'**
  String get legendConflictBody;

  /// No description provided for @legendConflictKeepMine.
  ///
  /// In en, this message translates to:
  /// **'Keep mine'**
  String get legendConflictKeepMine;

  /// No description provided for @legendConflictLoadTheirs.
  ///
  /// In en, this message translates to:
  /// **'Load newer version'**
  String get legendConflictLoadTheirs;

  /// No description provided for @legendConflictLoaded.
  ///
  /// In en, this message translates to:
  /// **'Loaded the newer version.'**
  String get legendConflictLoaded;

  /// No description provided for @legendImportedKept.
  ///
  /// In en, this message translates to:
  /// **'Imported — your canvas is unchanged. Find the new Tale in your Tales list.'**
  String get legendImportedKept;

  /// No description provided for @legendRunFailedMsg.
  ///
  /// In en, this message translates to:
  /// **'Could not run this workflow.'**
  String get legendRunFailedMsg;

  /// No description provided for @legendRunWorkflowTitle.
  ///
  /// In en, this message translates to:
  /// **'Run workflow'**
  String get legendRunWorkflowTitle;

  /// No description provided for @legendRunInputHint.
  ///
  /// In en, this message translates to:
  /// **'Input message for this run…'**
  String get legendRunInputHint;

  /// No description provided for @legendRunAction.
  ///
  /// In en, this message translates to:
  /// **'Run'**
  String get legendRunAction;

  /// No description provided for @legendPublishStateFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not update publish state.'**
  String get legendPublishStateFailed;

  /// No description provided for @legendRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get legendRemove;

  /// No description provided for @legendAlreadyConnected.
  ///
  /// In en, this message translates to:
  /// **'Already connected'**
  String get legendAlreadyConnected;

  /// No description provided for @legendJsonDownloaded.
  ///
  /// In en, this message translates to:
  /// **'Workflow exported as {p0}'**
  String legendJsonDownloaded(Object p0);

  /// No description provided for @legendReplaceCanvasTitle.
  ///
  /// In en, this message translates to:
  /// **'Replace canvas?'**
  String get legendReplaceCanvasTitle;

  /// No description provided for @legendReplace.
  ///
  /// In en, this message translates to:
  /// **'Replace'**
  String get legendReplace;

  /// No description provided for @legendNoSavedWorkflows.
  ///
  /// In en, this message translates to:
  /// **'No saved workflows yet.'**
  String get legendNoSavedWorkflows;

  /// No description provided for @legendLoadWorkflowTitle.
  ///
  /// In en, this message translates to:
  /// **'Load workflow'**
  String get legendLoadWorkflowTitle;

  /// No description provided for @legendUnsavedWarning.
  ///
  /// In en, this message translates to:
  /// **'Unsaved changes on the canvas will be lost.'**
  String get legendUnsavedWarning;

  /// No description provided for @legendVersionHistory.
  ///
  /// In en, this message translates to:
  /// **'Version history'**
  String get legendVersionHistory;

  /// No description provided for @legendVersionLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not load that version.'**
  String get legendVersionLoadFailed;

  /// No description provided for @legendNeedTwoVersions.
  ///
  /// In en, this message translates to:
  /// **'Need at least two saved versions to compare.'**
  String get legendNeedTwoVersions;

  /// No description provided for @legendVersionsLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not load the selected versions.'**
  String get legendVersionsLoadFailed;

  /// No description provided for @legendCanvasEmpty.
  ///
  /// In en, this message translates to:
  /// **'Canvas is empty.'**
  String get legendCanvasEmpty;

  /// No description provided for @legendTemplates.
  ///
  /// In en, this message translates to:
  /// **'Templates'**
  String get legendTemplates;

  /// No description provided for @legendJustNow.
  ///
  /// In en, this message translates to:
  /// **'just now'**
  String get legendJustNow;

  /// No description provided for @legendHelpAddNode.
  ///
  /// In en, this message translates to:
  /// **'Add a node'**
  String get legendHelpAddNode;

  /// No description provided for @legendHelpAddNodeDesc.
  ///
  /// In en, this message translates to:
  /// **'Click a type in the left palette'**
  String get legendHelpAddNodeDesc;

  /// No description provided for @legendHelpMoveNode.
  ///
  /// In en, this message translates to:
  /// **'Move a node'**
  String get legendHelpMoveNode;

  /// No description provided for @legendHelpMoveNodeDesc.
  ///
  /// In en, this message translates to:
  /// **'Drag its card anywhere on the canvas'**
  String get legendHelpMoveNodeDesc;

  /// No description provided for @legendHelpConnect.
  ///
  /// In en, this message translates to:
  /// **'Connect nodes'**
  String get legendHelpConnect;

  /// No description provided for @legendHelpConnectDesc.
  ///
  /// In en, this message translates to:
  /// **'Drag from a node\'s output port onto an input port'**
  String get legendHelpConnectDesc;

  /// No description provided for @legendHelpSelectConn.
  ///
  /// In en, this message translates to:
  /// **'Select a connection'**
  String get legendHelpSelectConn;

  /// No description provided for @legendHelpSelectConnDesc.
  ///
  /// In en, this message translates to:
  /// **'Click near its line — then Delete removes it'**
  String get legendHelpSelectConnDesc;

  /// No description provided for @legendHelpEditNode.
  ///
  /// In en, this message translates to:
  /// **'Edit a node'**
  String get legendHelpEditNode;

  /// No description provided for @legendHelpEditNodeDesc.
  ///
  /// In en, this message translates to:
  /// **'Select it and use the inspector on the right'**
  String get legendHelpEditNodeDesc;

  /// No description provided for @legendHelpPan.
  ///
  /// In en, this message translates to:
  /// **'Pan the canvas'**
  String get legendHelpPan;

  /// No description provided for @legendHelpPanDesc.
  ///
  /// In en, this message translates to:
  /// **'Drag empty space'**
  String get legendHelpPanDesc;

  /// No description provided for @legendZoom.
  ///
  /// In en, this message translates to:
  /// **'Zoom'**
  String get legendZoom;

  /// No description provided for @legendZoomDesc.
  ///
  /// In en, this message translates to:
  /// **'Mouse wheel, pinch, or the +/− controls in the corner'**
  String get legendZoomDesc;

  /// No description provided for @legendHelpDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete selection'**
  String get legendHelpDelete;

  /// No description provided for @legendHelpDeleteDesc.
  ///
  /// In en, this message translates to:
  /// **'Press Delete or Backspace'**
  String get legendHelpDeleteDesc;

  /// No description provided for @legendHelpSaveRun.
  ///
  /// In en, this message translates to:
  /// **'Save & run'**
  String get legendHelpSaveRun;

  /// No description provided for @legendHelpSaveRunDesc.
  ///
  /// In en, this message translates to:
  /// **'Save stores a revision; Run executes the workflow'**
  String get legendHelpSaveRunDesc;

  /// No description provided for @legendPublish.
  ///
  /// In en, this message translates to:
  /// **'Publish'**
  String get legendPublish;

  /// No description provided for @legendHelpPublishDesc.
  ///
  /// In en, this message translates to:
  /// **'Makes the workflow visible in the marketplace'**
  String get legendHelpPublishDesc;

  /// No description provided for @legendCanvasHelp.
  ///
  /// In en, this message translates to:
  /// **'Canvas help'**
  String get legendCanvasHelp;

  /// No description provided for @legendLayersCount.
  ///
  /// In en, this message translates to:
  /// **'NODES · {p0}'**
  String legendLayersCount(Object p0);

  /// No description provided for @legendFindNode.
  ///
  /// In en, this message translates to:
  /// **'Find node'**
  String get legendFindNode;

  /// No description provided for @legendFindNoMatch.
  ///
  /// In en, this message translates to:
  /// **'No node matches.'**
  String get legendFindNoMatch;

  /// No description provided for @legendFindShortcut.
  ///
  /// In en, this message translates to:
  /// **'/'**
  String get legendFindShortcut;

  /// No description provided for @legendMiniMap.
  ///
  /// In en, this message translates to:
  /// **'Map'**
  String get legendMiniMap;

  /// No description provided for @legendMiniMapCollapse.
  ///
  /// In en, this message translates to:
  /// **'Collapse map'**
  String get legendMiniMapCollapse;

  /// No description provided for @legendMiniMapExpand.
  ///
  /// In en, this message translates to:
  /// **'Expand map'**
  String get legendMiniMapExpand;

  /// No description provided for @legendShowMiniMap.
  ///
  /// In en, this message translates to:
  /// **'Show mini map'**
  String get legendShowMiniMap;

  /// No description provided for @legendHideMiniMap.
  ///
  /// In en, this message translates to:
  /// **'Hide mini map'**
  String get legendHideMiniMap;

  /// No description provided for @legendShowAgentAvatars.
  ///
  /// In en, this message translates to:
  /// **'Show agent avatars'**
  String get legendShowAgentAvatars;

  /// No description provided for @legendHideAgentAvatars.
  ///
  /// In en, this message translates to:
  /// **'Hide agent avatars'**
  String get legendHideAgentAvatars;

  /// No description provided for @legendAgentField.
  ///
  /// In en, this message translates to:
  /// **'Agent'**
  String get legendAgentField;

  /// No description provided for @legendAgentNone.
  ///
  /// In en, this message translates to:
  /// **'No agent chosen'**
  String get legendAgentNone;

  /// No description provided for @legendAgentChoose.
  ///
  /// In en, this message translates to:
  /// **'Choose agent'**
  String get legendAgentChoose;

  /// No description provided for @legendAgentChange.
  ///
  /// In en, this message translates to:
  /// **'Change'**
  String get legendAgentChange;

  /// No description provided for @legendAgentClear.
  ///
  /// In en, this message translates to:
  /// **'Remove agent'**
  String get legendAgentClear;

  /// No description provided for @legendAgentIdLabel.
  ///
  /// In en, this message translates to:
  /// **'Agent #{id}'**
  String legendAgentIdLabel(String id);

  /// No description provided for @legendAgentIdHint.
  ///
  /// In en, this message translates to:
  /// **'Agent id, e.g. 42'**
  String get legendAgentIdHint;

  /// No description provided for @legendAgentPickerTitle.
  ///
  /// In en, this message translates to:
  /// **'Choose an agent'**
  String get legendAgentPickerTitle;

  /// No description provided for @legendAgentPickerMine.
  ///
  /// In en, this message translates to:
  /// **'My agents'**
  String get legendAgentPickerMine;

  /// No description provided for @legendAgentPickerDiscover.
  ///
  /// In en, this message translates to:
  /// **'Discover'**
  String get legendAgentPickerDiscover;

  /// No description provided for @legendAgentPickerSearch.
  ///
  /// In en, this message translates to:
  /// **'Search agents'**
  String get legendAgentPickerSearch;

  /// No description provided for @legendAgentPickerLoading.
  ///
  /// In en, this message translates to:
  /// **'Loading agents'**
  String get legendAgentPickerLoading;

  /// No description provided for @legendAgentPickerFailed.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t load agents. Try again.'**
  String get legendAgentPickerFailed;

  /// No description provided for @legendAgentPickerMineEmpty.
  ///
  /// In en, this message translates to:
  /// **'Your Collection has no agents yet. Look in Discover.'**
  String get legendAgentPickerMineEmpty;

  /// No description provided for @legendAgentPickerNoResults.
  ///
  /// In en, this message translates to:
  /// **'No agents match.'**
  String get legendAgentPickerNoResults;

  /// No description provided for @legendAgentPickerChoose.
  ///
  /// In en, this message translates to:
  /// **'Choose {name}'**
  String legendAgentPickerChoose(String name);

  /// No description provided for @legendHelpFind.
  ///
  /// In en, this message translates to:
  /// **'Find node'**
  String get legendHelpFind;

  /// No description provided for @legendHelpFindDesc.
  ///
  /// In en, this message translates to:
  /// **'Ctrl+F or / opens the node list with a search. Arrow keys move, Enter jumps to the node, Esc closes.'**
  String get legendHelpFindDesc;

  /// No description provided for @legendHelpTidy.
  ///
  /// In en, this message translates to:
  /// **'Tidy up'**
  String get legendHelpTidy;

  /// No description provided for @legendHelpTidyDesc.
  ///
  /// In en, this message translates to:
  /// **'Ctrl+Shift+L lines the nodes up left to right. Ctrl+Z puts them back.'**
  String get legendHelpTidyDesc;

  /// No description provided for @legendHelpMiniMap.
  ///
  /// In en, this message translates to:
  /// **'Mini map'**
  String get legendHelpMiniMap;

  /// No description provided for @legendHelpMiniMapDesc.
  ///
  /// In en, this message translates to:
  /// **'Click or drag in the map (bottom right) to move the view. Turn it off from the … menu.'**
  String get legendHelpMiniMapDesc;

  /// No description provided for @legendCloseLayers.
  ///
  /// In en, this message translates to:
  /// **'Close layers'**
  String get legendCloseLayers;

  /// No description provided for @legendHelpSelect.
  ///
  /// In en, this message translates to:
  /// **'Select several'**
  String get legendHelpSelect;

  /// No description provided for @legendHelpSelectDesc.
  ///
  /// In en, this message translates to:
  /// **'Shift+click adds a node to the selection. Shift+drag on the empty canvas draws a selection box. Ctrl+A selects every node.'**
  String get legendHelpSelectDesc;

  /// No description provided for @legendHelpGroup.
  ///
  /// In en, this message translates to:
  /// **'Group'**
  String get legendHelpGroup;

  /// No description provided for @legendHelpGroupDesc.
  ///
  /// In en, this message translates to:
  /// **'Ctrl+G puts the selected nodes in a group, Ctrl+Shift+G ungroups them. The arrow on a group collapses it; drag its title to move it.'**
  String get legendHelpGroupDesc;

  /// No description provided for @legendGroupDefaultPrefix.
  ///
  /// In en, this message translates to:
  /// **'Group'**
  String get legendGroupDefaultPrefix;

  /// No description provided for @legendGroupAction.
  ///
  /// In en, this message translates to:
  /// **'Group'**
  String get legendGroupAction;

  /// No description provided for @legendUngroupAction.
  ///
  /// In en, this message translates to:
  /// **'Ungroup'**
  String get legendUngroupAction;

  /// No description provided for @legendAlignAction.
  ///
  /// In en, this message translates to:
  /// **'Align'**
  String get legendAlignAction;

  /// No description provided for @legendDeleteAction.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get legendDeleteAction;

  /// No description provided for @legendLabelEdgeAction.
  ///
  /// In en, this message translates to:
  /// **'Label edge'**
  String get legendLabelEdgeAction;

  /// No description provided for @legendSplitAction.
  ///
  /// In en, this message translates to:
  /// **'Split'**
  String get legendSplitAction;

  /// No description provided for @legendSelectionBar.
  ///
  /// In en, this message translates to:
  /// **'Selection actions'**
  String get legendSelectionBar;

  /// No description provided for @legendRenameGroup.
  ///
  /// In en, this message translates to:
  /// **'Rename group'**
  String get legendRenameGroup;

  /// No description provided for @legendGroupNameHint.
  ///
  /// In en, this message translates to:
  /// **'Group name'**
  String get legendGroupNameHint;

  /// No description provided for @legendCollapseGroup.
  ///
  /// In en, this message translates to:
  /// **'Collapse group'**
  String get legendCollapseGroup;

  /// No description provided for @legendExpandGroup.
  ///
  /// In en, this message translates to:
  /// **'Expand group'**
  String get legendExpandGroup;

  /// No description provided for @legendEdgeLabelHint.
  ///
  /// In en, this message translates to:
  /// **'Label, e.g. true'**
  String get legendEdgeLabelHint;

  /// No description provided for @legendAddTab.
  ///
  /// In en, this message translates to:
  /// **'Add'**
  String get legendAddTab;

  /// No description provided for @legendNodesTab.
  ///
  /// In en, this message translates to:
  /// **'Nodes'**
  String get legendNodesTab;

  /// No description provided for @legendShowSidePanel.
  ///
  /// In en, this message translates to:
  /// **'Show panel'**
  String get legendShowSidePanel;

  /// No description provided for @legendHideSidePanel.
  ///
  /// In en, this message translates to:
  /// **'Hide panel'**
  String get legendHideSidePanel;

  /// No description provided for @legendSectionStart.
  ///
  /// In en, this message translates to:
  /// **'Start'**
  String get legendSectionStart;

  /// No description provided for @legendSectionThink.
  ///
  /// In en, this message translates to:
  /// **'Think'**
  String get legendSectionThink;

  /// No description provided for @legendSectionDecide.
  ///
  /// In en, this message translates to:
  /// **'Decide'**
  String get legendSectionDecide;

  /// No description provided for @legendSectionAct.
  ///
  /// In en, this message translates to:
  /// **'Act'**
  String get legendSectionAct;

  /// No description provided for @legendSectionShape.
  ///
  /// In en, this message translates to:
  /// **'Shape'**
  String get legendSectionShape;

  /// No description provided for @legendUngrouped.
  ///
  /// In en, this message translates to:
  /// **'Not in a group'**
  String get legendUngrouped;

  /// No description provided for @legendNodesSelected.
  ///
  /// In en, this message translates to:
  /// **'{count} nodes selected'**
  String legendNodesSelected(int count);

  /// No description provided for @legendGroupSummary.
  ///
  /// In en, this message translates to:
  /// **'{title} · {count} nodes'**
  String legendGroupSummary(Object title, int count);

  /// No description provided for @legendWordmark.
  ///
  /// In en, this message translates to:
  /// **'LEGEND'**
  String get legendWordmark;

  /// No description provided for @legendUndo.
  ///
  /// In en, this message translates to:
  /// **'Undo last change'**
  String get legendUndo;

  /// No description provided for @legendRedo.
  ///
  /// In en, this message translates to:
  /// **'Redo'**
  String get legendRedo;

  /// No description provided for @legendHideGrid.
  ///
  /// In en, this message translates to:
  /// **'Hide grid'**
  String get legendHideGrid;

  /// No description provided for @legendShowGrid.
  ///
  /// In en, this message translates to:
  /// **'Show grid'**
  String get legendShowGrid;

  /// No description provided for @legendDisableSnap.
  ///
  /// In en, this message translates to:
  /// **'Disable snap-to-grid'**
  String get legendDisableSnap;

  /// No description provided for @legendSnapToGrid.
  ///
  /// In en, this message translates to:
  /// **'Snap to grid'**
  String get legendSnapToGrid;

  /// No description provided for @legendHideLayers.
  ///
  /// In en, this message translates to:
  /// **'Hide layers panel'**
  String get legendHideLayers;

  /// No description provided for @legendShowLayers.
  ///
  /// In en, this message translates to:
  /// **'Show layers panel'**
  String get legendShowLayers;

  /// No description provided for @legendMoreActions.
  ///
  /// In en, this message translates to:
  /// **'More actions'**
  String get legendMoreActions;

  /// No description provided for @legendNew.
  ///
  /// In en, this message translates to:
  /// **'New'**
  String get legendNew;

  /// No description provided for @legendNewTooltip.
  ///
  /// In en, this message translates to:
  /// **'Start a new blank workflow'**
  String get legendNewTooltip;

  /// No description provided for @legendPublishTooltip.
  ///
  /// In en, this message translates to:
  /// **'Publish this workflow so others can use it'**
  String get legendPublishTooltip;

  /// No description provided for @legendImport.
  ///
  /// In en, this message translates to:
  /// **'Import'**
  String get legendImport;

  /// No description provided for @legendHelp.
  ///
  /// In en, this message translates to:
  /// **'Help'**
  String get legendHelp;

  /// No description provided for @legendRunTooltip.
  ///
  /// In en, this message translates to:
  /// **'Run this workflow now'**
  String get legendRunTooltip;

  /// No description provided for @legendExecute.
  ///
  /// In en, this message translates to:
  /// **'Execute'**
  String get legendExecute;

  /// No description provided for @legendCompareVersions.
  ///
  /// In en, this message translates to:
  /// **'Compare versions'**
  String get legendCompareVersions;

  /// No description provided for @legendPickTwoVersions.
  ///
  /// In en, this message translates to:
  /// **'Pick two versions to compare.'**
  String get legendPickTwoVersions;

  /// No description provided for @legendCompare.
  ///
  /// In en, this message translates to:
  /// **'Compare'**
  String get legendCompare;

  /// No description provided for @legendNoDiff.
  ///
  /// In en, this message translates to:
  /// **'No structural differences between these versions.'**
  String get legendNoDiff;

  /// No description provided for @legendSaving.
  ///
  /// In en, this message translates to:
  /// **'Saving…'**
  String get legendSaving;

  /// No description provided for @legendPaletteTrigger.
  ///
  /// In en, this message translates to:
  /// **'Trigger'**
  String get legendPaletteTrigger;

  /// No description provided for @legendPaletteAgent.
  ///
  /// In en, this message translates to:
  /// **'Agent'**
  String get legendPaletteAgent;

  /// No description provided for @legendPaletteCondition.
  ///
  /// In en, this message translates to:
  /// **'Condition'**
  String get legendPaletteCondition;

  /// No description provided for @legendPaletteCheck.
  ///
  /// In en, this message translates to:
  /// **'Check'**
  String get legendPaletteCheck;

  /// No description provided for @legendPaletteLore.
  ///
  /// In en, this message translates to:
  /// **'Lore'**
  String get legendPaletteLore;

  /// No description provided for @legendPalettePrompt.
  ///
  /// In en, this message translates to:
  /// **'Prompt'**
  String get legendPalettePrompt;

  /// No description provided for @legendCatalogUnavailable.
  ///
  /// In en, this message translates to:
  /// **'The component catalog could not be loaded, so only the core nodes are listed.'**
  String get legendCatalogUnavailable;

  /// No description provided for @legendCatalogRetry.
  ///
  /// In en, this message translates to:
  /// **'Retry'**
  String get legendCatalogRetry;

  /// No description provided for @legendPaletteSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search nodes'**
  String get legendPaletteSearchHint;

  /// No description provided for @legendPaletteCategoryFlow.
  ///
  /// In en, this message translates to:
  /// **'Flow'**
  String get legendPaletteCategoryFlow;

  /// No description provided for @legendPaletteCategoryLogic.
  ///
  /// In en, this message translates to:
  /// **'Logic'**
  String get legendPaletteCategoryLogic;

  /// No description provided for @legendPaletteCategoryIntegration.
  ///
  /// In en, this message translates to:
  /// **'Integration'**
  String get legendPaletteCategoryIntegration;

  /// No description provided for @legendPaletteCategoryText.
  ///
  /// In en, this message translates to:
  /// **'Text'**
  String get legendPaletteCategoryText;

  /// No description provided for @legendCatalogUnknown.
  ///
  /// In en, this message translates to:
  /// **'This component is not in the catalog the server sent, so it cannot be edited here. Its settings are kept as they are.'**
  String get legendCatalogUnknown;

  /// No description provided for @legendCatalogRequired.
  ///
  /// In en, this message translates to:
  /// **'required'**
  String get legendCatalogRequired;

  /// No description provided for @legendImportedOriginalTitle.
  ///
  /// In en, this message translates to:
  /// **'Imported node'**
  String get legendImportedOriginalTitle;

  /// No description provided for @legendImportedOriginalBody.
  ///
  /// In en, this message translates to:
  /// **'No Legend component matches this node yet, so it passes its input through. What the export said is kept here.'**
  String get legendImportedOriginalBody;

  /// No description provided for @legendImportedSource.
  ///
  /// In en, this message translates to:
  /// **'Source'**
  String get legendImportedSource;

  /// No description provided for @legendImportedType.
  ///
  /// In en, this message translates to:
  /// **'Original type'**
  String get legendImportedType;

  /// No description provided for @legendImportedVersion.
  ///
  /// In en, this message translates to:
  /// **'Version'**
  String get legendImportedVersion;

  /// No description provided for @legendImportedParams.
  ///
  /// In en, this message translates to:
  /// **'Settings'**
  String get legendImportedParams;

  /// No description provided for @legendImportedSecrets.
  ///
  /// In en, this message translates to:
  /// **'Credentials (not imported)'**
  String get legendImportedSecrets;

  /// No description provided for @legendImportedTruncated.
  ///
  /// In en, this message translates to:
  /// **'The settings were too large to keep.'**
  String get legendImportedTruncated;

  /// No description provided for @legendForeignSourceTitle.
  ///
  /// In en, this message translates to:
  /// **'Component source'**
  String get legendForeignSourceTitle;

  /// No description provided for @legendCredentialsNone.
  ///
  /// In en, this message translates to:
  /// **'This component has no secret fields.'**
  String get legendCredentialsNone;

  /// No description provided for @legendCredentialsPick.
  ///
  /// In en, this message translates to:
  /// **'Pick which of your stored credentials fills each secret field. A workflow keeps only the name.'**
  String get legendCredentialsPick;

  /// No description provided for @legendCredentialUnset.
  ///
  /// In en, this message translates to:
  /// **'None chosen'**
  String get legendCredentialUnset;

  /// No description provided for @legendCredentialMissing.
  ///
  /// In en, this message translates to:
  /// **'{name} (not in your credentials)'**
  String legendCredentialMissing(String name);

  /// No description provided for @legendCredentialAdd.
  ///
  /// In en, this message translates to:
  /// **'Add credential'**
  String get legendCredentialAdd;

  /// No description provided for @legendCredentialDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Add a credential'**
  String get legendCredentialDialogTitle;

  /// No description provided for @legendCredentialName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get legendCredentialName;

  /// No description provided for @legendCredentialNameHelp.
  ///
  /// In en, this message translates to:
  /// **'Letters, digits, _ . or -. Workflows store this name, never the value.'**
  String get legendCredentialNameHelp;

  /// No description provided for @legendCredentialValue.
  ///
  /// In en, this message translates to:
  /// **'Value'**
  String get legendCredentialValue;

  /// No description provided for @legendCredentialValueHelp.
  ///
  /// In en, this message translates to:
  /// **'Stored encrypted under your wallet. It cannot be read back.'**
  String get legendCredentialValueHelp;

  /// No description provided for @legendCredentialsLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not load your credentials.'**
  String get legendCredentialsLoadFailed;

  /// No description provided for @legendCredentialSaveFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not save the credential.'**
  String get legendCredentialSaveFailed;

  /// No description provided for @legendPaletteExpand.
  ///
  /// In en, this message translates to:
  /// **'Expand palette'**
  String get legendPaletteExpand;

  /// No description provided for @legendPaletteCollapse.
  ///
  /// In en, this message translates to:
  /// **'Collapse palette'**
  String get legendPaletteCollapse;

  /// No description provided for @legendPaletteNoResults.
  ///
  /// In en, this message translates to:
  /// **'No matching nodes'**
  String get legendPaletteNoResults;

  /// No description provided for @legendPaletteDragHint.
  ///
  /// In en, this message translates to:
  /// **'Drag onto the canvas or tap to add'**
  String get legendPaletteDragHint;

  /// No description provided for @legendReleaseHint.
  ///
  /// In en, this message translates to:
  /// **'Release on an input port to connect'**
  String get legendReleaseHint;

  /// No description provided for @legendZoomIn.
  ///
  /// In en, this message translates to:
  /// **'Zoom in'**
  String get legendZoomIn;

  /// No description provided for @legendZoomOut.
  ///
  /// In en, this message translates to:
  /// **'Zoom out'**
  String get legendZoomOut;

  /// No description provided for @legendFitToCanvas.
  ///
  /// In en, this message translates to:
  /// **'Fit to canvas'**
  String get legendFitToCanvas;

  /// No description provided for @legendInspectorEmpty.
  ///
  /// In en, this message translates to:
  /// **'Select a node to inspect its configuration.'**
  String get legendInspectorEmpty;

  /// No description provided for @legendNodeInspector.
  ///
  /// In en, this message translates to:
  /// **'NODE INSPECTOR'**
  String get legendNodeInspector;

  /// No description provided for @legendFieldLabel.
  ///
  /// In en, this message translates to:
  /// **'LABEL'**
  String get legendFieldLabel;

  /// No description provided for @legendVariableRef.
  ///
  /// In en, this message translates to:
  /// **'VARIABLE REF'**
  String get legendVariableRef;

  /// No description provided for @legendLlmProvider.
  ///
  /// In en, this message translates to:
  /// **'LLM PROVIDER'**
  String get legendLlmProvider;

  /// No description provided for @legendModelTier.
  ///
  /// In en, this message translates to:
  /// **'MODEL TIER'**
  String get legendModelTier;

  /// No description provided for @legendMcpToolsets.
  ///
  /// In en, this message translates to:
  /// **'MCP TOOLSETS'**
  String get legendMcpToolsets;

  /// No description provided for @legendLoreSlug.
  ///
  /// In en, this message translates to:
  /// **'LORE SLUG'**
  String get legendLoreSlug;

  /// No description provided for @legendLoreTopK.
  ///
  /// In en, this message translates to:
  /// **'TOP-K'**
  String get legendLoreTopK;

  /// No description provided for @legendConditionRules.
  ///
  /// In en, this message translates to:
  /// **'RULES'**
  String get legendConditionRules;

  /// No description provided for @legendAddRule.
  ///
  /// In en, this message translates to:
  /// **'Add rule'**
  String get legendAddRule;

  /// No description provided for @legendRemoveRule.
  ///
  /// In en, this message translates to:
  /// **'Remove rule'**
  String get legendRemoveRule;

  /// No description provided for @legendRuleFieldHint.
  ///
  /// In en, this message translates to:
  /// **'input or a node output reference'**
  String get legendRuleFieldHint;

  /// No description provided for @legendRuleValueHint.
  ///
  /// In en, this message translates to:
  /// **'value'**
  String get legendRuleValueHint;

  /// No description provided for @legendDeleteNode.
  ///
  /// In en, this message translates to:
  /// **'Delete node'**
  String get legendDeleteNode;

  /// No description provided for @legendEdgeInspector.
  ///
  /// In en, this message translates to:
  /// **'CONNECTION'**
  String get legendEdgeInspector;

  /// No description provided for @legendAddCondition.
  ///
  /// In en, this message translates to:
  /// **'Add condition'**
  String get legendAddCondition;

  /// No description provided for @legendDeleteConnection.
  ///
  /// In en, this message translates to:
  /// **'Delete connection'**
  String get legendDeleteConnection;

  /// No description provided for @legendCanvasHint.
  ///
  /// In en, this message translates to:
  /// **'Drag node headers to reposition. Drag from a port to draw a typed edge.'**
  String get legendCanvasHint;

  /// No description provided for @legendWorkflowPublished.
  ///
  /// In en, this message translates to:
  /// **'Workflow published'**
  String get legendWorkflowPublished;

  /// No description provided for @legendPublicBadge.
  ///
  /// In en, this message translates to:
  /// **'PUBLIC'**
  String get legendPublicBadge;

  /// No description provided for @legendPublishedBody.
  ///
  /// In en, this message translates to:
  /// **'Anyone can now import or fork it from Workflows.'**
  String get legendPublishedBody;

  /// No description provided for @legendView.
  ///
  /// In en, this message translates to:
  /// **'View'**
  String get legendView;

  /// No description provided for @legendImportFailed.
  ///
  /// In en, this message translates to:
  /// **'Import failed'**
  String get legendImportFailed;

  /// No description provided for @legendImportWorkflowTitle.
  ///
  /// In en, this message translates to:
  /// **'Import workflow'**
  String get legendImportWorkflowTitle;

  /// No description provided for @legendPasteJson.
  ///
  /// In en, this message translates to:
  /// **'PASTE EXPORT'**
  String get legendPasteJson;

  /// No description provided for @legendPasteSample.
  ///
  /// In en, this message translates to:
  /// **'Paste sample'**
  String get legendPasteSample;

  /// No description provided for @legendDropFile.
  ///
  /// In en, this message translates to:
  /// **'Drop an export file, or browse'**
  String get legendDropFile;

  /// No description provided for @legendAnalyzing.
  ///
  /// In en, this message translates to:
  /// **'Analyzing…'**
  String get legendAnalyzing;

  /// No description provided for @legendAnalyze.
  ///
  /// In en, this message translates to:
  /// **'Analyze'**
  String get legendAnalyze;

  /// No description provided for @legendPublishDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Publish workflow'**
  String get legendPublishDialogTitle;

  /// No description provided for @legendPublishDialogUpdateTitle.
  ///
  /// In en, this message translates to:
  /// **'Update published workflow'**
  String get legendPublishDialogUpdateTitle;

  /// No description provided for @legendPublishLivePill.
  ///
  /// In en, this message translates to:
  /// **'This workflow is public.'**
  String get legendPublishLivePill;

  /// No description provided for @legendPublishNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Workflow name'**
  String get legendPublishNameLabel;

  /// No description provided for @legendPublishNameHint.
  ///
  /// In en, this message translates to:
  /// **'Name your workflow'**
  String get legendPublishNameHint;

  /// No description provided for @legendPublishDescLabel.
  ///
  /// In en, this message translates to:
  /// **'Short description'**
  String get legendPublishDescLabel;

  /// No description provided for @legendPublishDescHint.
  ///
  /// In en, this message translates to:
  /// **'What does this workflow do? One or two lines.'**
  String get legendPublishDescHint;

  /// No description provided for @legendPublishOptional.
  ///
  /// In en, this message translates to:
  /// **'optional'**
  String get legendPublishOptional;

  /// No description provided for @commonRequiredMark.
  ///
  /// In en, this message translates to:
  /// **'*'**
  String get commonRequiredMark;

  /// No description provided for @legendPublishDescCounter.
  ///
  /// In en, this message translates to:
  /// **'{p0} / {p1}'**
  String legendPublishDescCounter(Object p0, Object p1);

  /// No description provided for @legendPublishVisibilityLabel.
  ///
  /// In en, this message translates to:
  /// **'Visibility'**
  String get legendPublishVisibilityLabel;

  /// No description provided for @legendPublishPublic.
  ///
  /// In en, this message translates to:
  /// **'Public'**
  String get legendPublishPublic;

  /// No description provided for @legendPublishPublicDesc.
  ///
  /// In en, this message translates to:
  /// **'Anyone can discover, run and fork it from Discover.'**
  String get legendPublishPublicDesc;

  /// No description provided for @legendPublishPrivate.
  ///
  /// In en, this message translates to:
  /// **'Private'**
  String get legendPublishPrivate;

  /// No description provided for @legendPublishPrivateDesc.
  ///
  /// In en, this message translates to:
  /// **'Only you can see it. It disappears from Discover.'**
  String get legendPublishPrivateDesc;

  /// No description provided for @legendPublishPreview.
  ///
  /// In en, this message translates to:
  /// **'PREVIEW'**
  String get legendPublishPreview;

  /// No description provided for @legendPublishSummary.
  ///
  /// In en, this message translates to:
  /// **'{p0} nodes · {p1} connections · {p2} agents'**
  String legendPublishSummary(Object p0, Object p1, Object p2);

  /// No description provided for @legendPublishCta.
  ///
  /// In en, this message translates to:
  /// **'Publish'**
  String get legendPublishCta;

  /// No description provided for @legendPublishUpdateCta.
  ///
  /// In en, this message translates to:
  /// **'Update'**
  String get legendPublishUpdateCta;

  /// No description provided for @legendPublishUnpublish.
  ///
  /// In en, this message translates to:
  /// **'Unpublish'**
  String get legendPublishUnpublish;

  /// No description provided for @legendPublishing.
  ///
  /// In en, this message translates to:
  /// **'Publishing…'**
  String get legendPublishing;

  /// No description provided for @legendPublishUpdating.
  ///
  /// In en, this message translates to:
  /// **'Updating…'**
  String get legendPublishUpdating;

  /// No description provided for @legendPublishNameRequired.
  ///
  /// In en, this message translates to:
  /// **'Name is required'**
  String get legendPublishNameRequired;

  /// No description provided for @legendPublishNameTooShort.
  ///
  /// In en, this message translates to:
  /// **'Name must be at least 3 characters'**
  String get legendPublishNameTooShort;

  /// No description provided for @legendPublishDoneTitle.
  ///
  /// In en, this message translates to:
  /// **'{p0} is live'**
  String legendPublishDoneTitle(Object p0);

  /// No description provided for @legendPublishDoneBody.
  ///
  /// In en, this message translates to:
  /// **'It\'s now discoverable in the Workflows tab. Share it, or keep building.'**
  String get legendPublishDoneBody;

  /// No description provided for @legendPublishDoneBack.
  ///
  /// In en, this message translates to:
  /// **'Back to editor'**
  String get legendPublishDoneBack;

  /// No description provided for @legendPublishDoneView.
  ///
  /// In en, this message translates to:
  /// **'View in Workflows'**
  String get legendPublishDoneView;

  /// No description provided for @legendUnpublishedTitle.
  ///
  /// In en, this message translates to:
  /// **'Workflow unpublished'**
  String get legendUnpublishedTitle;

  /// No description provided for @legendUnpublishedBody.
  ///
  /// In en, this message translates to:
  /// **'It\'s private again and no longer listed in Discover.'**
  String get legendUnpublishedBody;

  /// No description provided for @legendBrowseFile.
  ///
  /// In en, this message translates to:
  /// **'Browse files'**
  String get legendBrowseFile;

  /// No description provided for @legendDropFileHere.
  ///
  /// In en, this message translates to:
  /// **'Drop the file to load it'**
  String get legendDropFileHere;

  /// No description provided for @legendReadingFile.
  ///
  /// In en, this message translates to:
  /// **'Reading file…'**
  String get legendReadingFile;

  /// No description provided for @legendRemoveFile.
  ///
  /// In en, this message translates to:
  /// **'Remove file'**
  String get legendRemoveFile;

  /// No description provided for @legendFileWrongType.
  ///
  /// In en, this message translates to:
  /// **'That file type is not supported. Use the .json export (Dify: .yml or .json) and try again.'**
  String get legendFileWrongType;

  /// No description provided for @legendFileTooLarge.
  ///
  /// In en, this message translates to:
  /// **'That file is larger than 2 MB. Workflow exports are usually a few hundred KB — check you picked the right file.'**
  String get legendFileTooLarge;

  /// No description provided for @legendFileEmpty.
  ///
  /// In en, this message translates to:
  /// **'That file is empty.'**
  String get legendFileEmpty;

  /// No description provided for @legendFileMalformed.
  ///
  /// In en, this message translates to:
  /// **'That file is not valid JSON. It may be truncated or from a different tool.'**
  String get legendFileMalformed;

  /// No description provided for @legendNeedWorkflowHint.
  ///
  /// In en, this message translates to:
  /// **'Add a workflow to analyze'**
  String get legendNeedWorkflowHint;

  /// No description provided for @legendNeedAnalyzeHint.
  ///
  /// In en, this message translates to:
  /// **'Run analyze first'**
  String get legendNeedAnalyzeHint;

  /// No description provided for @legendImportAuthTitle.
  ///
  /// In en, this message translates to:
  /// **'Sign in to import'**
  String get legendImportAuthTitle;

  /// No description provided for @legendImportAuthBody.
  ///
  /// In en, this message translates to:
  /// **'Importing saves the workflow to your account, so you need to be signed in.'**
  String get legendImportAuthBody;

  /// No description provided for @legendImportAuthCta.
  ///
  /// In en, this message translates to:
  /// **'Sign in'**
  String get legendImportAuthCta;

  /// No description provided for @legendFlowiseDesc.
  ///
  /// In en, this message translates to:
  /// **'Flowise chatflow'**
  String get legendFlowiseDesc;

  /// No description provided for @legendLangflowDesc.
  ///
  /// In en, this message translates to:
  /// **'Langflow graph'**
  String get legendLangflowDesc;

  /// No description provided for @legendDifyDesc.
  ///
  /// In en, this message translates to:
  /// **'Dify workflow'**
  String get legendDifyDesc;

  /// No description provided for @legendImportCanvasNodes.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 node on the canvas} other{{count} nodes on the canvas}}'**
  String legendImportCanvasNodes(int count);

  /// No description provided for @legendImportSource.
  ///
  /// In en, this message translates to:
  /// **'Source · {source}'**
  String legendImportSource(String source);

  /// No description provided for @legendImportGroupTranslated.
  ///
  /// In en, this message translates to:
  /// **'Translated'**
  String get legendImportGroupTranslated;

  /// No description provided for @legendImportGroupMapped.
  ///
  /// In en, this message translates to:
  /// **'Mapped'**
  String get legendImportGroupMapped;

  /// No description provided for @legendImportGroupBind.
  ///
  /// In en, this message translates to:
  /// **'Connect by hand'**
  String get legendImportGroupBind;

  /// No description provided for @legendImportGroupUnsupported.
  ///
  /// In en, this message translates to:
  /// **'Not supported'**
  String get legendImportGroupUnsupported;

  /// No description provided for @legendImportGroupTranslatedHint.
  ///
  /// In en, this message translates to:
  /// **'Runs the same way in Legend.'**
  String get legendImportGroupTranslatedHint;

  /// No description provided for @legendImportGroupMappedHint.
  ///
  /// In en, this message translates to:
  /// **'Became the closest Legend node. Check the note on each one.'**
  String get legendImportGroupMappedHint;

  /// No description provided for @legendImportGroupBindHint.
  ///
  /// In en, this message translates to:
  /// **'Placeholders. Connect a toolset or a Lore to make them run.'**
  String get legendImportGroupBindHint;

  /// No description provided for @legendImportGroupUnsupportedHint.
  ///
  /// In en, this message translates to:
  /// **'Placeholders that pass their input through. Edges around them are kept.'**
  String get legendImportGroupUnsupportedHint;

  /// No description provided for @legendImportFoldedInto.
  ///
  /// In en, this message translates to:
  /// **'Folded into {node}'**
  String legendImportFoldedInto(String node);

  /// No description provided for @legendImportGroupCount.
  ///
  /// In en, this message translates to:
  /// **'{title} · {count}'**
  String legendImportGroupCount(String title, int count);

  /// No description provided for @legendImportReview.
  ///
  /// In en, this message translates to:
  /// **'review'**
  String get legendImportReview;

  /// No description provided for @legendImportSecretsTitle.
  ///
  /// In en, this message translates to:
  /// **'Credentials to add'**
  String get legendImportSecretsTitle;

  /// No description provided for @legendImportSecretsBody.
  ///
  /// In en, this message translates to:
  /// **'Credentials are never imported. Add these before you run the workflow:'**
  String get legendImportSecretsBody;

  /// No description provided for @legendImportVariables.
  ///
  /// In en, this message translates to:
  /// **'Workflow inputs: {names}'**
  String legendImportVariables(String names);

  /// No description provided for @missionSteps.
  ///
  /// In en, this message translates to:
  /// **'{p0}/{p1} steps'**
  String missionSteps(Object p0, Object p1);

  /// No description provided for @missionDetailAwaiting.
  ///
  /// In en, this message translates to:
  /// **'Awaiting your approval · {p0}'**
  String missionDetailAwaiting(Object p0);

  /// No description provided for @missionStatusAwaiting.
  ///
  /// In en, this message translates to:
  /// **'Awaiting'**
  String get missionStatusAwaiting;

  /// No description provided for @missionActionReview.
  ///
  /// In en, this message translates to:
  /// **'Review'**
  String get missionActionReview;

  /// No description provided for @missionDetailCompleted.
  ///
  /// In en, this message translates to:
  /// **'Completed · {p0} · {p1}⚡'**
  String missionDetailCompleted(Object p0, Object p1);

  /// No description provided for @missionStatusDone.
  ///
  /// In en, this message translates to:
  /// **'Done'**
  String get missionStatusDone;

  /// No description provided for @missionActionView.
  ///
  /// In en, this message translates to:
  /// **'View'**
  String get missionActionView;

  /// No description provided for @missionDetailFailedMsg.
  ///
  /// In en, this message translates to:
  /// **'Failed · {p0}'**
  String missionDetailFailedMsg(Object p0);

  /// No description provided for @missionDetailFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed · {p0}'**
  String missionDetailFailed(Object p0);

  /// No description provided for @missionStatusError.
  ///
  /// In en, this message translates to:
  /// **'Error'**
  String get missionStatusError;

  /// No description provided for @missionActionRetry.
  ///
  /// In en, this message translates to:
  /// **'Retry'**
  String get missionActionRetry;

  /// No description provided for @missionNoRuns.
  ///
  /// In en, this message translates to:
  /// **'No runs yet'**
  String get missionNoRuns;

  /// No description provided for @missionEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'Execute a Legend workflow to see its run here.'**
  String get missionEmptyBody;

  /// No description provided for @missionOpenLegend.
  ///
  /// In en, this message translates to:
  /// **'Open Legend'**
  String get missionOpenLegend;

  /// No description provided for @missionEyebrow.
  ///
  /// In en, this message translates to:
  /// **'YOUR MISSIONS'**
  String get missionEyebrow;

  /// No description provided for @missionTitle.
  ///
  /// In en, this message translates to:
  /// **'Tale'**
  String get missionTitle;

  /// No description provided for @missionSynced.
  ///
  /// In en, this message translates to:
  /// **'Synced'**
  String get missionSynced;

  /// No description provided for @missionNewMission.
  ///
  /// In en, this message translates to:
  /// **'New mission'**
  String get missionNewMission;

  /// No description provided for @missionSemantic.
  ///
  /// In en, this message translates to:
  /// **'Mission {p0}, {p1}'**
  String missionSemantic(Object p0, Object p1);

  /// No description provided for @comingSoonLabel.
  ///
  /// In en, this message translates to:
  /// **'Coming soon'**
  String get comingSoonLabel;

  /// No description provided for @profileFollowAuthPrompt.
  ///
  /// In en, this message translates to:
  /// **'Sign in to follow creators'**
  String get profileFollowAuthPrompt;

  /// No description provided for @profileConnect.
  ///
  /// In en, this message translates to:
  /// **'Connect'**
  String get profileConnect;

  /// No description provided for @profileFollowError.
  ///
  /// In en, this message translates to:
  /// **'Could not update follow state — try again.'**
  String get profileFollowError;

  /// No description provided for @profileErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'This creator has no profile yet'**
  String get profileErrorTitle;

  /// No description provided for @profileErrorBody.
  ///
  /// In en, this message translates to:
  /// **'The profile could not be loaded — the wallet may be unknown.'**
  String get profileErrorBody;

  /// No description provided for @profilePublishedAgents.
  ///
  /// In en, this message translates to:
  /// **'PUBLISHED AGENTS'**
  String get profilePublishedAgents;

  /// No description provided for @profileNoAgentsTitle.
  ///
  /// In en, this message translates to:
  /// **'No published agents yet'**
  String get profileNoAgentsTitle;

  /// No description provided for @profileNoAgentsBody.
  ///
  /// In en, this message translates to:
  /// **'When this creator publishes agents they will show up here.'**
  String get profileNoAgentsBody;

  /// No description provided for @profileFollowing.
  ///
  /// In en, this message translates to:
  /// **'Following'**
  String get profileFollowing;

  /// No description provided for @profileFollow.
  ///
  /// In en, this message translates to:
  /// **'Follow'**
  String get profileFollow;

  /// No description provided for @profileAgentSemantic.
  ///
  /// In en, this message translates to:
  /// **'Agent {p0}, {p1}'**
  String profileAgentSemantic(Object p0, Object p1);

  /// No description provided for @reflexKicker.
  ///
  /// In en, this message translates to:
  /// **'AUTOMATIONS'**
  String get reflexKicker;

  /// No description provided for @reflexTitle.
  ///
  /// In en, this message translates to:
  /// **'Reflexes'**
  String get reflexTitle;

  /// No description provided for @reflexSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Always-on automations that react on their own.'**
  String get reflexSubtitle;

  /// No description provided for @reflexNewButton.
  ///
  /// In en, this message translates to:
  /// **'New Reflex'**
  String get reflexNewButton;

  /// No description provided for @reflexStatusPaused.
  ///
  /// In en, this message translates to:
  /// **'Paused'**
  String get reflexStatusPaused;

  /// No description provided for @reflexStatusFiring.
  ///
  /// In en, this message translates to:
  /// **'Firing'**
  String get reflexStatusFiring;

  /// No description provided for @reflexStatusIdle.
  ///
  /// In en, this message translates to:
  /// **'Idle'**
  String get reflexStatusIdle;

  /// No description provided for @reflexStatusArmed.
  ///
  /// In en, this message translates to:
  /// **'Armed'**
  String get reflexStatusArmed;

  /// No description provided for @reflexCardSemantic.
  ///
  /// In en, this message translates to:
  /// **'Reflex {p0}'**
  String reflexCardSemantic(Object p0);

  /// No description provided for @reflexFireCount.
  ///
  /// In en, this message translates to:
  /// **'× {p0}'**
  String reflexFireCount(Object p0);

  /// No description provided for @reflexArmSemantic.
  ///
  /// In en, this message translates to:
  /// **'Arm {p0}'**
  String reflexArmSemantic(Object p0);

  /// No description provided for @reflexBackToReflexes.
  ///
  /// In en, this message translates to:
  /// **'Back to Reflexes'**
  String get reflexBackToReflexes;

  /// No description provided for @reflexArmedPill.
  ///
  /// In en, this message translates to:
  /// **'ARMED'**
  String get reflexArmedPill;

  /// No description provided for @reflexDryRun.
  ///
  /// In en, this message translates to:
  /// **'Dry run'**
  String get reflexDryRun;

  /// No description provided for @reflexNodeSemantic.
  ///
  /// In en, this message translates to:
  /// **'{p0} node {p1}'**
  String reflexNodeSemantic(Object p0, Object p1);

  /// No description provided for @reflexSectionSource.
  ///
  /// In en, this message translates to:
  /// **'SOURCE'**
  String get reflexSectionSource;

  /// No description provided for @reflexEventFilter.
  ///
  /// In en, this message translates to:
  /// **'EVENT FILTER'**
  String get reflexEventFilter;

  /// No description provided for @reflexSigningSecret.
  ///
  /// In en, this message translates to:
  /// **'SIGNING SECRET'**
  String get reflexSigningSecret;

  /// No description provided for @reflexContextReads.
  ///
  /// In en, this message translates to:
  /// **'CONTEXT READS'**
  String get reflexContextReads;

  /// No description provided for @reflexAddRead.
  ///
  /// In en, this message translates to:
  /// **'Add a read'**
  String get reflexAddRead;

  /// No description provided for @reflexSectionDecision.
  ///
  /// In en, this message translates to:
  /// **'DECISION'**
  String get reflexSectionDecision;

  /// No description provided for @reflexModel.
  ///
  /// In en, this message translates to:
  /// **'MODEL'**
  String get reflexModel;

  /// No description provided for @reflexCondition.
  ///
  /// In en, this message translates to:
  /// **'CONDITION'**
  String get reflexCondition;

  /// No description provided for @reflexBranchTrue.
  ///
  /// In en, this message translates to:
  /// **'true → Reaction'**
  String get reflexBranchTrue;

  /// No description provided for @reflexBranchFalse.
  ///
  /// In en, this message translates to:
  /// **'false → Stop'**
  String get reflexBranchFalse;

  /// No description provided for @reflexGuardrails.
  ///
  /// In en, this message translates to:
  /// **'GUARDRAILS'**
  String get reflexGuardrails;

  /// No description provided for @reflexRefractoryTitle.
  ///
  /// In en, this message translates to:
  /// **'Refractory period'**
  String get reflexRefractoryTitle;

  /// No description provided for @reflexRefractorySub.
  ///
  /// In en, this message translates to:
  /// **'Cooldown before it can re-fire'**
  String get reflexRefractorySub;

  /// No description provided for @reflexApprovalTitle.
  ///
  /// In en, this message translates to:
  /// **'Requires human approval'**
  String get reflexApprovalTitle;

  /// No description provided for @reflexApprovalSub.
  ///
  /// In en, this message translates to:
  /// **'Pause & wait before reacting'**
  String get reflexApprovalSub;

  /// No description provided for @reflexRequiresApproval.
  ///
  /// In en, this message translates to:
  /// **'Requires approval'**
  String get reflexRequiresApproval;

  /// No description provided for @reflexSectionAction.
  ///
  /// In en, this message translates to:
  /// **'ACTION'**
  String get reflexSectionAction;

  /// No description provided for @reflexSectionTarget.
  ///
  /// In en, this message translates to:
  /// **'TARGET'**
  String get reflexSectionTarget;

  /// No description provided for @reflexOnFailure.
  ///
  /// In en, this message translates to:
  /// **'ON FAILURE'**
  String get reflexOnFailure;

  /// No description provided for @reflexRetryTitle.
  ///
  /// In en, this message translates to:
  /// **'Retry policy'**
  String get reflexRetryTitle;

  /// No description provided for @reflexRetrySub.
  ///
  /// In en, this message translates to:
  /// **'Exponential backoff'**
  String get reflexRetrySub;

  /// No description provided for @reflexDecreaseRefractory.
  ///
  /// In en, this message translates to:
  /// **'Decrease refractory period'**
  String get reflexDecreaseRefractory;

  /// No description provided for @reflexIncreaseRefractory.
  ///
  /// In en, this message translates to:
  /// **'Increase refractory period'**
  String get reflexIncreaseRefractory;

  /// No description provided for @reflexNextEligible.
  ///
  /// In en, this message translates to:
  /// **'next eligible in '**
  String get reflexNextEligible;

  /// No description provided for @reflexFiringHistory.
  ///
  /// In en, this message translates to:
  /// **'FIRING HISTORY'**
  String get reflexFiringHistory;

  /// No description provided for @reflexDecisionLabel.
  ///
  /// In en, this message translates to:
  /// **'Decision'**
  String get reflexDecisionLabel;

  /// No description provided for @reflexReactionLabel.
  ///
  /// In en, this message translates to:
  /// **'Reaction'**
  String get reflexReactionLabel;

  /// No description provided for @reflexPerStageDuration.
  ///
  /// In en, this message translates to:
  /// **'PER-STAGE DURATION'**
  String get reflexPerStageDuration;

  /// No description provided for @reflexLatencyNote.
  ///
  /// In en, this message translates to:
  /// **'Cognition dominates latency — most credits spent here.'**
  String get reflexLatencyNote;

  /// No description provided for @settingsAccount.
  ///
  /// In en, this message translates to:
  /// **'ACCOUNT'**
  String get settingsAccount;

  /// No description provided for @settingsTitle.
  ///
  /// In en, this message translates to:
  /// **'Settings'**
  String get settingsTitle;

  /// No description provided for @settingsTheme.
  ///
  /// In en, this message translates to:
  /// **'Theme'**
  String get settingsTheme;

  /// No description provided for @settingsThemeSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Every look is first-class. Choose one, or follow your system.'**
  String get settingsThemeSubtitle;

  /// No description provided for @settingsThemeMidnight.
  ///
  /// In en, this message translates to:
  /// **'Midnight'**
  String get settingsThemeMidnight;

  /// No description provided for @settingsThemeDark.
  ///
  /// In en, this message translates to:
  /// **'Dark'**
  String get settingsThemeDark;

  /// No description provided for @settingsThemeLight.
  ///
  /// In en, this message translates to:
  /// **'Light'**
  String get settingsThemeLight;

  /// No description provided for @settingsThemeSystem.
  ///
  /// In en, this message translates to:
  /// **'System'**
  String get settingsThemeSystem;

  /// No description provided for @settingsApiKeys.
  ///
  /// In en, this message translates to:
  /// **'API Keys'**
  String get settingsApiKeys;

  /// No description provided for @settingsNewKey.
  ///
  /// In en, this message translates to:
  /// **'New key'**
  String get settingsNewKey;

  /// No description provided for @settingsKeyWarnPre.
  ///
  /// In en, this message translates to:
  /// **'A key\'s secret is shown '**
  String get settingsKeyWarnPre;

  /// No description provided for @settingsKeyWarnOnce.
  ///
  /// In en, this message translates to:
  /// **'once'**
  String get settingsKeyWarnOnce;

  /// No description provided for @settingsNoApiKeys.
  ///
  /// In en, this message translates to:
  /// **'No API keys yet.'**
  String get settingsNoApiKeys;

  /// No description provided for @settingsRevokeKeyTitle.
  ///
  /// In en, this message translates to:
  /// **'Revoke this API key?'**
  String get settingsRevokeKeyTitle;

  /// No description provided for @settingsRevokeKeyBody.
  ///
  /// In en, this message translates to:
  /// **'Every app using “{name}” stops working right away. This cannot be undone.'**
  String settingsRevokeKeyBody(String name);

  /// No description provided for @settingsRevokeKeyConfirm.
  ///
  /// In en, this message translates to:
  /// **'Revoke key'**
  String get settingsRevokeKeyConfirm;

  /// No description provided for @settingsRevokeKeyDone.
  ///
  /// In en, this message translates to:
  /// **'“{name}” was revoked.'**
  String settingsRevokeKeyDone(String name);

  /// No description provided for @settingsRevokeKeyFailed.
  ///
  /// In en, this message translates to:
  /// **'The key could not be revoked. Try again.'**
  String get settingsRevokeKeyFailed;

  /// No description provided for @settingsConnectWalletKeys.
  ///
  /// In en, this message translates to:
  /// **'Sign in to create API keys.'**
  String get settingsConnectWalletKeys;

  /// No description provided for @settingsErrKeyName.
  ///
  /// In en, this message translates to:
  /// **'Give the key a name.'**
  String get settingsErrKeyName;

  /// No description provided for @settingsErrKeyScope.
  ///
  /// In en, this message translates to:
  /// **'Pick at least one scope.'**
  String get settingsErrKeyScope;

  /// No description provided for @settingsErrKeyCreate.
  ///
  /// In en, this message translates to:
  /// **'Could not create the key — try again.'**
  String get settingsErrKeyCreate;

  /// No description provided for @settingsNewApiKeyTitle.
  ///
  /// In en, this message translates to:
  /// **'New API key'**
  String get settingsNewApiKeyTitle;

  /// No description provided for @settingsKeyNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Key name'**
  String get settingsKeyNameLabel;

  /// No description provided for @settingsFieldName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get settingsFieldName;

  /// No description provided for @settingsScopes.
  ///
  /// In en, this message translates to:
  /// **'SCOPES'**
  String get settingsScopes;

  /// No description provided for @settingsCreateKey.
  ///
  /// In en, this message translates to:
  /// **'Create key'**
  String get settingsCreateKey;

  /// No description provided for @settingsCopyKeyTitle.
  ///
  /// In en, this message translates to:
  /// **'Copy your key now'**
  String get settingsCopyKeyTitle;

  /// No description provided for @settingsCopyTooltip.
  ///
  /// In en, this message translates to:
  /// **'Copy'**
  String get settingsCopyTooltip;

  /// No description provided for @settingsKeyCopied.
  ///
  /// In en, this message translates to:
  /// **'Key copied to clipboard.'**
  String get settingsKeyCopied;

  /// No description provided for @settingsDone.
  ///
  /// In en, this message translates to:
  /// **'Done'**
  String get settingsDone;

  /// No description provided for @settingsRevoke.
  ///
  /// In en, this message translates to:
  /// **'Revoke'**
  String get settingsRevoke;

  /// No description provided for @settingsLastUsed.
  ///
  /// In en, this message translates to:
  /// **'last used {date}'**
  String settingsLastUsed(String date);

  /// No description provided for @settingsEnterSpecUrl.
  ///
  /// In en, this message translates to:
  /// **'Enter the full http(s) URL of an OpenAPI spec first.'**
  String get settingsEnterSpecUrl;

  /// No description provided for @settingsImportSuccess.
  ///
  /// In en, this message translates to:
  /// **'Imported \"{name}\" — {count} tools generated'**
  String settingsImportSuccess(String name, int count);

  /// No description provided for @settingsImportFailed.
  ///
  /// In en, this message translates to:
  /// **'Import failed.'**
  String get settingsImportFailed;

  /// No description provided for @settingsImporting.
  ///
  /// In en, this message translates to:
  /// **'Importing…'**
  String get settingsImporting;

  /// No description provided for @settingsImportGenerate.
  ///
  /// In en, this message translates to:
  /// **'Import & generate tools'**
  String get settingsImportGenerate;

  /// No description provided for @toolsetImportModeOpenapi.
  ///
  /// In en, this message translates to:
  /// **'OpenAPI spec'**
  String get toolsetImportModeOpenapi;

  /// No description provided for @toolsetImportModeMcp.
  ///
  /// In en, this message translates to:
  /// **'MCP server'**
  String get toolsetImportModeMcp;

  /// No description provided for @toolsetImportModeLore.
  ///
  /// In en, this message translates to:
  /// **'Lore'**
  String get toolsetImportModeLore;

  /// No description provided for @toolsetImportMcpBaseCrossLinkNote.
  ///
  /// In en, this message translates to:
  /// **'Looking to register an on-prem MCP endpoint (an embassy) instead? That\'s a different registry.'**
  String get toolsetImportMcpBaseCrossLinkNote;

  /// No description provided for @toolsetImportMcpBaseCrossLinkAction.
  ///
  /// In en, this message translates to:
  /// **'Go to MCP Bases →'**
  String get toolsetImportMcpBaseCrossLinkAction;

  /// No description provided for @toolsetImportOpenapiNoPreviewNotice.
  ///
  /// In en, this message translates to:
  /// **'There\'s no preview here — importing commits immediately. Tools that require a header or cookie parameter are skipped automatically and listed below.'**
  String get toolsetImportOpenapiNoPreviewNotice;

  /// No description provided for @toolsetImportLoreSlug.
  ///
  /// In en, this message translates to:
  /// **'Knowledge base'**
  String get toolsetImportLoreSlug;

  /// No description provided for @toolsetImportLoreHint.
  ///
  /// In en, this message translates to:
  /// **'Pick a Knowledge Base to expose as search_lore + list_documents tools'**
  String get toolsetImportLoreHint;

  /// No description provided for @toolsetImportLoreName.
  ///
  /// In en, this message translates to:
  /// **'Toolset name — optional'**
  String get toolsetImportLoreName;

  /// No description provided for @toolsetImportLoreSubmit.
  ///
  /// In en, this message translates to:
  /// **'Register Lore toolset'**
  String get toolsetImportLoreSubmit;

  /// No description provided for @toolsetImportLoreNoBases.
  ///
  /// In en, this message translates to:
  /// **'No Lore knowledge bases yet — create one under Lore first.'**
  String get toolsetImportLoreNoBases;

  /// No description provided for @toolsetImportSpecUrl.
  ///
  /// In en, this message translates to:
  /// **'OpenAPI spec URL'**
  String get toolsetImportSpecUrl;

  /// No description provided for @toolsetImportMcpPasteConfig.
  ///
  /// In en, this message translates to:
  /// **'Paste .mcp.json'**
  String get toolsetImportMcpPasteConfig;

  /// No description provided for @toolsetImportMcpConfigDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Paste a .mcp.json config'**
  String get toolsetImportMcpConfigDialogTitle;

  /// No description provided for @toolsetImportMcpConfigFieldHint.
  ///
  /// In en, this message translates to:
  /// **'Paste the contents of a .mcp.json file, or just its \"mcpServers\" object'**
  String get toolsetImportMcpConfigFieldHint;

  /// No description provided for @toolsetImportMcpConfigParse.
  ///
  /// In en, this message translates to:
  /// **'Parse'**
  String get toolsetImportMcpConfigParse;

  /// No description provided for @toolsetImportMcpConfigInvalidJson.
  ///
  /// In en, this message translates to:
  /// **'That doesn\'t look like valid JSON.'**
  String get toolsetImportMcpConfigInvalidJson;

  /// No description provided for @toolsetImportMcpConfigNoEntries.
  ///
  /// In en, this message translates to:
  /// **'No server entries found in that JSON.'**
  String get toolsetImportMcpConfigNoEntries;

  /// No description provided for @toolsetImportMcpConfigImportSelected.
  ///
  /// In en, this message translates to:
  /// **'Import selected ({count})'**
  String toolsetImportMcpConfigImportSelected(int count);

  /// No description provided for @toolsetImportMcpConfigDone.
  ///
  /// In en, this message translates to:
  /// **'Done'**
  String get toolsetImportMcpConfigDone;

  /// No description provided for @toolsetImportMcpConfigResultSuccess.
  ///
  /// In en, this message translates to:
  /// **'✓ Imported'**
  String get toolsetImportMcpConfigResultSuccess;

  /// No description provided for @toolsetImportMcpConfigResultFailed.
  ///
  /// In en, this message translates to:
  /// **'✗ {error}'**
  String toolsetImportMcpConfigResultFailed(String error);

  /// No description provided for @toolsetImportMcpConfigUnsupportedCommand.
  ///
  /// In en, this message translates to:
  /// **'Command not supported: {command}. Only npx, uvx and deno can run published packages.'**
  String toolsetImportMcpConfigUnsupportedCommand(String command);

  /// No description provided for @toolsetImportMcpConfigUnsupportedNoUrl.
  ///
  /// In en, this message translates to:
  /// **'No usable URL or command found in this entry.'**
  String get toolsetImportMcpConfigUnsupportedNoUrl;

  /// No description provided for @toolsetImportMcpConfigDetectedUrl.
  ///
  /// In en, this message translates to:
  /// **'Underlying URL in the arguments: {url}'**
  String toolsetImportMcpConfigDetectedUrl(String url);

  /// No description provided for @toolsetImportMcpConfigExtraHeadersIgnored.
  ///
  /// In en, this message translates to:
  /// **'This entry has more than one header — only the first is used.'**
  String get toolsetImportMcpConfigExtraHeadersIgnored;

  /// No description provided for @toolsetImportMcpConfigPlaceholderValue.
  ///
  /// In en, this message translates to:
  /// **'The header value is an environment-variable reference, not a real secret — enter it yourself after filling the form.'**
  String get toolsetImportMcpConfigPlaceholderValue;

  /// No description provided for @toolsetImportMcpConfigFilledSuccess.
  ///
  /// In en, this message translates to:
  /// **'Filled in from \"{key}\".'**
  String toolsetImportMcpConfigFilledSuccess(String key);

  /// No description provided for @toolsetImportMcpName.
  ///
  /// In en, this message translates to:
  /// **'Toolset name'**
  String get toolsetImportMcpName;

  /// No description provided for @toolsetImportMcpUrl.
  ///
  /// In en, this message translates to:
  /// **'MCP endpoint URL'**
  String get toolsetImportMcpUrl;

  /// No description provided for @toolsetImportMcpUrlHint.
  ///
  /// In en, this message translates to:
  /// **'https://mcp.example.com/mcp'**
  String get toolsetImportMcpUrlHint;

  /// No description provided for @toolsetImportMcpServerType.
  ///
  /// In en, this message translates to:
  /// **'Server type'**
  String get toolsetImportMcpServerType;

  /// No description provided for @toolsetImportMcpTransportRemote.
  ///
  /// In en, this message translates to:
  /// **'Remote URL'**
  String get toolsetImportMcpTransportRemote;

  /// No description provided for @toolsetImportMcpTransportLocal.
  ///
  /// In en, this message translates to:
  /// **'Local command'**
  String get toolsetImportMcpTransportLocal;

  /// No description provided for @toolsetImportMcpCommand.
  ///
  /// In en, this message translates to:
  /// **'Command'**
  String get toolsetImportMcpCommand;

  /// No description provided for @toolsetImportMcpCommandHelper.
  ///
  /// In en, this message translates to:
  /// **'npx, uvx or deno — and only a package an administrator has approved'**
  String get toolsetImportMcpCommandHelper;

  /// No description provided for @toolsetImportMcpCommandInvalid.
  ///
  /// In en, this message translates to:
  /// **'Command not supported: {command}. Only npx, uvx and deno can run published packages.'**
  String toolsetImportMcpCommandInvalid(String command);

  /// No description provided for @toolsetImportMcpLocalNotice.
  ///
  /// In en, this message translates to:
  /// **'The server runs in an isolated sandbox on the platform, and only a package an administrator has approved at an exact version can run. Credentials go in the environment variables below, not in an auth header.'**
  String get toolsetImportMcpLocalNotice;

  /// No description provided for @toolsetImportMcpArgs.
  ///
  /// In en, this message translates to:
  /// **'Arguments'**
  String get toolsetImportMcpArgs;

  /// No description provided for @toolsetImportMcpArgsHint.
  ///
  /// In en, this message translates to:
  /// **'One per row, in order — e.g. -y, mcp-remote, https://mcp.example.com/mcp'**
  String get toolsetImportMcpArgsHint;

  /// No description provided for @toolsetImportMcpArgAdd.
  ///
  /// In en, this message translates to:
  /// **'Add argument'**
  String get toolsetImportMcpArgAdd;

  /// No description provided for @toolsetImportMcpArgLabel.
  ///
  /// In en, this message translates to:
  /// **'Argument {index}'**
  String toolsetImportMcpArgLabel(int index);

  /// No description provided for @toolsetImportMcpArgRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove argument'**
  String get toolsetImportMcpArgRemove;

  /// No description provided for @toolsetImportMcpArgMoveUp.
  ///
  /// In en, this message translates to:
  /// **'Move argument up'**
  String get toolsetImportMcpArgMoveUp;

  /// No description provided for @toolsetImportMcpArgMoveDown.
  ///
  /// In en, this message translates to:
  /// **'Move argument down'**
  String get toolsetImportMcpArgMoveDown;

  /// No description provided for @toolsetImportMcpEnv.
  ///
  /// In en, this message translates to:
  /// **'Environment variables'**
  String get toolsetImportMcpEnv;

  /// No description provided for @toolsetImportMcpEnvAdd.
  ///
  /// In en, this message translates to:
  /// **'Add variable'**
  String get toolsetImportMcpEnvAdd;

  /// No description provided for @toolsetImportMcpEnvKey.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get toolsetImportMcpEnvKey;

  /// No description provided for @toolsetImportMcpEnvValue.
  ///
  /// In en, this message translates to:
  /// **'Value'**
  String get toolsetImportMcpEnvValue;

  /// No description provided for @toolsetImportMcpEnvRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove variable'**
  String get toolsetImportMcpEnvRemove;

  /// No description provided for @toolsetImportMcpConfigLocalCommand.
  ///
  /// In en, this message translates to:
  /// **'Local command: {command}'**
  String toolsetImportMcpConfigLocalCommand(String command);

  /// No description provided for @toolsetImportMcpConfigEnvCount.
  ///
  /// In en, this message translates to:
  /// **'{count} environment variable(s) carried over.'**
  String toolsetImportMcpConfigEnvCount(int count);

  /// No description provided for @toolsetImportMcpAuthParam.
  ///
  /// In en, this message translates to:
  /// **'Auth header — optional'**
  String get toolsetImportMcpAuthParam;

  /// No description provided for @toolsetImportMcpAuthParamHint.
  ///
  /// In en, this message translates to:
  /// **'Authorization'**
  String get toolsetImportMcpAuthParamHint;

  /// No description provided for @toolsetImportMcpAuthToken.
  ///
  /// In en, this message translates to:
  /// **'Auth token — optional, sent verbatim (add the \"Bearer \" prefix yourself)'**
  String get toolsetImportMcpAuthToken;

  /// No description provided for @toolsetImportAuthMode.
  ///
  /// In en, this message translates to:
  /// **'Authentication'**
  String get toolsetImportAuthMode;

  /// No description provided for @toolsetImportAuthNone.
  ///
  /// In en, this message translates to:
  /// **'None'**
  String get toolsetImportAuthNone;

  /// No description provided for @toolsetImportAuthToken.
  ///
  /// In en, this message translates to:
  /// **'Bearer / API key'**
  String get toolsetImportAuthToken;

  /// No description provided for @toolsetImportAuthOauth.
  ///
  /// In en, this message translates to:
  /// **'OAuth (refresh token)'**
  String get toolsetImportAuthOauth;

  /// No description provided for @toolsetImportOauthTokenEndpoint.
  ///
  /// In en, this message translates to:
  /// **'Token endpoint'**
  String get toolsetImportOauthTokenEndpoint;

  /// No description provided for @toolsetImportOauthTokenEndpointHint.
  ///
  /// In en, this message translates to:
  /// **'https://provider.example/oauth/token'**
  String get toolsetImportOauthTokenEndpointHint;

  /// No description provided for @toolsetImportOauthHelper.
  ///
  /// In en, this message translates to:
  /// **'Service-to-service only: paste credentials you already hold. No browser sign-in step is performed.'**
  String get toolsetImportOauthHelper;

  /// No description provided for @toolsetImportOauthNotConnectHeading.
  ///
  /// In en, this message translates to:
  /// **'This isn\'t a \"Connect\" button.'**
  String get toolsetImportOauthNotConnectHeading;

  /// No description provided for @toolsetImportOauthNotConnectBody.
  ///
  /// In en, this message translates to:
  /// **'Agent Tale only supports the non-interactive refresh-token grant — there\'s no browser consent screen. Get these four values from your provider\'s developer console.'**
  String get toolsetImportOauthNotConnectBody;

  /// No description provided for @toolsetImportMcpPreviewOauthHint.
  ///
  /// In en, this message translates to:
  /// **'Preview also validates these credentials against the token endpoint before anything is saved.'**
  String get toolsetImportMcpPreviewOauthHint;

  /// No description provided for @toolsetImportOauthClientId.
  ///
  /// In en, this message translates to:
  /// **'Client ID'**
  String get toolsetImportOauthClientId;

  /// No description provided for @toolsetImportOauthClientSecret.
  ///
  /// In en, this message translates to:
  /// **'Client secret — optional for public clients'**
  String get toolsetImportOauthClientSecret;

  /// No description provided for @toolsetImportOauthRefreshToken.
  ///
  /// In en, this message translates to:
  /// **'Refresh token'**
  String get toolsetImportOauthRefreshToken;

  /// No description provided for @toolsetImportMcpSubmit.
  ///
  /// In en, this message translates to:
  /// **'Register MCP server'**
  String get toolsetImportMcpSubmit;

  /// No description provided for @toolsetImportMcpFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not register the MCP server.'**
  String get toolsetImportMcpFailed;

  /// No description provided for @toolsetImportStdioChecking.
  ///
  /// In en, this message translates to:
  /// **'Checking the approved package list…'**
  String get toolsetImportStdioChecking;

  /// No description provided for @toolsetImportStdioResolveFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not check the approved package list. Try again.'**
  String get toolsetImportStdioResolveFailed;

  /// No description provided for @toolsetImportStdioPending.
  ///
  /// In en, this message translates to:
  /// **'{package} {version} is not approved yet.'**
  String toolsetImportStdioPending(String package, String version);

  /// No description provided for @toolsetImportStdioUnsupported.
  ///
  /// In en, this message translates to:
  /// **'Can\'t run this entry: {reason}'**
  String toolsetImportStdioUnsupported(String reason);

  /// No description provided for @toolsetImportStdioRejected.
  ///
  /// In en, this message translates to:
  /// **'An administrator rejected this package version.'**
  String get toolsetImportStdioRejected;

  /// No description provided for @toolsetImportStdioRequest.
  ///
  /// In en, this message translates to:
  /// **'Request approval'**
  String get toolsetImportStdioRequest;

  /// No description provided for @toolsetImportStdioRequested.
  ///
  /// In en, this message translates to:
  /// **'Approval requested — an administrator will review it.'**
  String get toolsetImportStdioRequested;

  /// No description provided for @toolsetImportStdioRequestFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not send the approval request.'**
  String get toolsetImportStdioRequestFailed;

  /// No description provided for @toolsetImportStdioPinned.
  ///
  /// In en, this message translates to:
  /// **'Will run {version}, the version pinned by the approved list.'**
  String toolsetImportStdioPinned(String version);

  /// No description provided for @toolsetImportStdioApprovedVersions.
  ///
  /// In en, this message translates to:
  /// **'Approved versions: {versions}'**
  String toolsetImportStdioApprovedVersions(String versions);

  /// No description provided for @toolsetImportStdioEnvRequired.
  ///
  /// In en, this message translates to:
  /// **'Fill in the environment variables this package needs: {keys}'**
  String toolsetImportStdioEnvRequired(String keys);

  /// No description provided for @toolsetImportMcpConfigStdioDisabled.
  ///
  /// In en, this message translates to:
  /// **'Local commands are not enabled on this server.'**
  String get toolsetImportMcpConfigStdioDisabled;

  /// No description provided for @toolsetImportMcpConfigEnvNeeded.
  ///
  /// In en, this message translates to:
  /// **'Enter a value for each variable before importing.'**
  String get toolsetImportMcpConfigEnvNeeded;

  /// No description provided for @stdioPkgTab.
  ///
  /// In en, this message translates to:
  /// **'Local Command Packages'**
  String get stdioPkgTab;

  /// No description provided for @embassyTabPolicies.
  ///
  /// In en, this message translates to:
  /// **'Policies'**
  String get embassyTabPolicies;

  /// No description provided for @embassyLoadMore.
  ///
  /// In en, this message translates to:
  /// **'Load more'**
  String get embassyLoadMore;

  /// No description provided for @embassyPendingOnChain.
  ///
  /// In en, this message translates to:
  /// **'Sent — pending on chain. It will show here once the transaction is confirmed.'**
  String get embassyPendingOnChain;

  /// No description provided for @embassySendTitle.
  ///
  /// In en, this message translates to:
  /// **'Send a tool call'**
  String get embassySendTitle;

  /// No description provided for @embassyNoSendablePeers.
  ///
  /// In en, this message translates to:
  /// **'No active outbound link yet. Propose one under Links; once the other node accepts it, it appears here.'**
  String get embassyNoSendablePeers;

  /// No description provided for @embassyPeerLabel.
  ///
  /// In en, this message translates to:
  /// **'Remote node'**
  String get embassyPeerLabel;

  /// No description provided for @embassyToolLabel.
  ///
  /// In en, this message translates to:
  /// **'Tool'**
  String get embassyToolLabel;

  /// No description provided for @embassyToolInvalid.
  ///
  /// In en, this message translates to:
  /// **'Pick a tool in the form toolset/tool.'**
  String get embassyToolInvalid;

  /// No description provided for @embassyArgsLabel.
  ///
  /// In en, this message translates to:
  /// **'Arguments (JSON)'**
  String get embassyArgsLabel;

  /// No description provided for @embassyArgsNotJson.
  ///
  /// In en, this message translates to:
  /// **'This isn\'t valid JSON.'**
  String get embassyArgsNotJson;

  /// No description provided for @embassyArgsNotObject.
  ///
  /// In en, this message translates to:
  /// **'Arguments must be a JSON object.'**
  String get embassyArgsNotObject;

  /// No description provided for @embassySendAction.
  ///
  /// In en, this message translates to:
  /// **'Send job'**
  String get embassySendAction;

  /// No description provided for @embassyJobSubmitted.
  ///
  /// In en, this message translates to:
  /// **'Job submitted.'**
  String get embassyJobSubmitted;

  /// No description provided for @embassyHistoryTitle.
  ///
  /// In en, this message translates to:
  /// **'Sent tool calls'**
  String get embassyHistoryTitle;

  /// No description provided for @embassyResultOk.
  ///
  /// In en, this message translates to:
  /// **'Completed successfully'**
  String get embassyResultOk;

  /// No description provided for @embassyResultFailed.
  ///
  /// In en, this message translates to:
  /// **'The tool reported an error: {error}'**
  String embassyResultFailed(String error);

  /// No description provided for @embassyResultShredded.
  ///
  /// In en, this message translates to:
  /// **'The result was deleted after its retention period.'**
  String get embassyResultShredded;

  /// No description provided for @embassyResultLoading.
  ///
  /// In en, this message translates to:
  /// **'Loading result…'**
  String get embassyResultLoading;

  /// No description provided for @embassyCancelJob.
  ///
  /// In en, this message translates to:
  /// **'Cancel job'**
  String get embassyCancelJob;

  /// No description provided for @embassyJobCancelled.
  ///
  /// In en, this message translates to:
  /// **'Job cancelled.'**
  String get embassyJobCancelled;

  /// No description provided for @embassyJobStateSubmitted.
  ///
  /// In en, this message translates to:
  /// **'Submitted'**
  String get embassyJobStateSubmitted;

  /// No description provided for @embassyJobStateCreating.
  ///
  /// In en, this message translates to:
  /// **'Creating'**
  String get embassyJobStateCreating;

  /// No description provided for @embassyJobStateOpen.
  ///
  /// In en, this message translates to:
  /// **'Open'**
  String get embassyJobStateOpen;

  /// No description provided for @embassyJobStateReceived.
  ///
  /// In en, this message translates to:
  /// **'Received'**
  String get embassyJobStateReceived;

  /// No description provided for @embassyJobStateWaitingApproval.
  ///
  /// In en, this message translates to:
  /// **'Waiting approval'**
  String get embassyJobStateWaitingApproval;

  /// No description provided for @embassyJobStateAccepted.
  ///
  /// In en, this message translates to:
  /// **'Accepted'**
  String get embassyJobStateAccepted;

  /// No description provided for @embassyJobStateRunning.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get embassyJobStateRunning;

  /// No description provided for @embassyJobStateCompleted.
  ///
  /// In en, this message translates to:
  /// **'Completed'**
  String get embassyJobStateCompleted;

  /// No description provided for @embassyJobStateRejected.
  ///
  /// In en, this message translates to:
  /// **'Rejected'**
  String get embassyJobStateRejected;

  /// No description provided for @embassyJobStateCancelled.
  ///
  /// In en, this message translates to:
  /// **'Cancelled'**
  String get embassyJobStateCancelled;

  /// No description provided for @embassyJobStateExpired.
  ///
  /// In en, this message translates to:
  /// **'Expired'**
  String get embassyJobStateExpired;

  /// No description provided for @embassyJobStateFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get embassyJobStateFailed;

  /// No description provided for @embassyReason0.
  ///
  /// In en, this message translates to:
  /// **'Unspecified'**
  String get embassyReason0;

  /// No description provided for @embassyReason1.
  ///
  /// In en, this message translates to:
  /// **'Policy or scope'**
  String get embassyReason1;

  /// No description provided for @embassyReason2.
  ///
  /// In en, this message translates to:
  /// **'Rate or quota'**
  String get embassyReason2;

  /// No description provided for @embassyReason3.
  ///
  /// In en, this message translates to:
  /// **'Size'**
  String get embassyReason3;

  /// No description provided for @embassyReason4.
  ///
  /// In en, this message translates to:
  /// **'Link'**
  String get embassyReason4;

  /// No description provided for @embassyReason5.
  ///
  /// In en, this message translates to:
  /// **'Officer decision'**
  String get embassyReason5;

  /// No description provided for @embassyReason6.
  ///
  /// In en, this message translates to:
  /// **'Key revoked'**
  String get embassyReason6;

  /// No description provided for @embassyReason7.
  ///
  /// In en, this message translates to:
  /// **'Blob fetch or hash'**
  String get embassyReason7;

  /// No description provided for @embassyReason8.
  ///
  /// In en, this message translates to:
  /// **'Duplicate blob'**
  String get embassyReason8;

  /// No description provided for @embassyInboxEmpty.
  ///
  /// In en, this message translates to:
  /// **'Nothing is waiting for approval.'**
  String get embassyInboxEmpty;

  /// No description provided for @embassyApprove.
  ///
  /// In en, this message translates to:
  /// **'Approve'**
  String get embassyApprove;

  /// No description provided for @embassyReject.
  ///
  /// In en, this message translates to:
  /// **'Reject'**
  String get embassyReject;

  /// No description provided for @embassyLinksEmpty.
  ///
  /// In en, this message translates to:
  /// **'No links yet.'**
  String get embassyLinksEmpty;

  /// No description provided for @embassyLinkAccept.
  ///
  /// In en, this message translates to:
  /// **'Accept'**
  String get embassyLinkAccept;

  /// No description provided for @embassyLinkCounter.
  ///
  /// In en, this message translates to:
  /// **'Counter-offer'**
  String get embassyLinkCounter;

  /// No description provided for @embassyLinkAcceptCounter.
  ///
  /// In en, this message translates to:
  /// **'Accept counter-offer'**
  String get embassyLinkAcceptCounter;

  /// No description provided for @embassyLinkReject.
  ///
  /// In en, this message translates to:
  /// **'Reject'**
  String get embassyLinkReject;

  /// No description provided for @embassyLinkRevoke.
  ///
  /// In en, this message translates to:
  /// **'Revoke'**
  String get embassyLinkRevoke;

  /// No description provided for @embassyLinkGrant.
  ///
  /// In en, this message translates to:
  /// **'Extra grant'**
  String get embassyLinkGrant;

  /// No description provided for @embassyLinkAttachScope.
  ///
  /// In en, this message translates to:
  /// **'Attach tool list'**
  String get embassyLinkAttachScope;

  /// No description provided for @embassyLinkRejectTitle.
  ///
  /// In en, this message translates to:
  /// **'Reject this offer?'**
  String get embassyLinkRejectTitle;

  /// No description provided for @embassyLinkRejectBody.
  ///
  /// In en, this message translates to:
  /// **'The pending offer with {peer} is rejected on chain.'**
  String embassyLinkRejectBody(String peer);

  /// No description provided for @embassyLinkRevokeTitle.
  ///
  /// In en, this message translates to:
  /// **'Revoke this link?'**
  String get embassyLinkRevokeTitle;

  /// No description provided for @embassyLinkRevokeBody.
  ///
  /// In en, this message translates to:
  /// **'The link with {peer} is revoked on chain. Jobs over it stop being accepted.'**
  String embassyLinkRevokeBody(String peer);

  /// No description provided for @embassyLinkSent.
  ///
  /// In en, this message translates to:
  /// **'Sent to the chain.'**
  String get embassyLinkSent;

  /// No description provided for @embassyScopeExactHint.
  ///
  /// In en, this message translates to:
  /// **'Enter exactly the list the other node offered you. If it doesn\'t match the hash on chain, nothing is sent.'**
  String get embassyScopeExactHint;

  /// No description provided for @embassyScopeKindLabel.
  ///
  /// In en, this message translates to:
  /// **'Which list'**
  String get embassyScopeKindLabel;

  /// No description provided for @embassyScopeKindPending.
  ///
  /// In en, this message translates to:
  /// **'Pending offer'**
  String get embassyScopeKindPending;

  /// No description provided for @embassyScopeKindAgreed.
  ///
  /// In en, this message translates to:
  /// **'Agreed scope'**
  String get embassyScopeKindAgreed;

  /// No description provided for @embassyScopeKindGrant.
  ///
  /// In en, this message translates to:
  /// **'Extra grant'**
  String get embassyScopeKindGrant;

  /// No description provided for @embassyScopeLabel.
  ///
  /// In en, this message translates to:
  /// **'Tools'**
  String get embassyScopeLabel;

  /// No description provided for @embassyScopeHelper.
  ///
  /// In en, this message translates to:
  /// **'One toolset/tool per line (or comma-separated).'**
  String get embassyScopeHelper;

  /// No description provided for @embassyScopeEmpty.
  ///
  /// In en, this message translates to:
  /// **'Add at least one tool.'**
  String get embassyScopeEmpty;

  /// No description provided for @embassyScopeBadEntry.
  ///
  /// In en, this message translates to:
  /// **'\"{entry}\" isn\'t in the form toolset/tool.'**
  String embassyScopeBadEntry(String entry);

  /// No description provided for @embassyScopeTooMany.
  ///
  /// In en, this message translates to:
  /// **'At most {max} tools.'**
  String embassyScopeTooMany(int max);

  /// No description provided for @embassyProposeTitle.
  ///
  /// In en, this message translates to:
  /// **'Propose a link'**
  String get embassyProposeTitle;

  /// No description provided for @embassyPeerAddressLabel.
  ///
  /// In en, this message translates to:
  /// **'Node address'**
  String get embassyPeerAddressLabel;

  /// No description provided for @embassyAddressInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter a 0x address with 40 hex characters.'**
  String get embassyAddressInvalid;

  /// No description provided for @embassyPropose.
  ///
  /// In en, this message translates to:
  /// **'Propose link'**
  String get embassyPropose;

  /// No description provided for @embassyPoliciesBlurb.
  ///
  /// In en, this message translates to:
  /// **'Any matching deny rule rejects the job. All other jobs require Officer approval.'**
  String get embassyPoliciesBlurb;

  /// No description provided for @embassyPoliciesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No rules yet — every inbound job waits for approval.'**
  String get embassyPoliciesEmpty;

  /// No description provided for @embassyPolicyModeApprove.
  ///
  /// In en, this message translates to:
  /// **'Request Officer approval'**
  String get embassyPolicyModeApprove;

  /// No description provided for @embassyPolicyModeDeny.
  ///
  /// In en, this message translates to:
  /// **'Deny'**
  String get embassyPolicyModeDeny;

  /// No description provided for @embassyPolicyPeerLabel.
  ///
  /// In en, this message translates to:
  /// **'Node'**
  String get embassyPolicyPeerLabel;

  /// No description provided for @embassyPolicyPeerHint.
  ///
  /// In en, this message translates to:
  /// **'0x… or *'**
  String get embassyPolicyPeerHint;

  /// No description provided for @embassyPolicyToolLabel.
  ///
  /// In en, this message translates to:
  /// **'Tool'**
  String get embassyPolicyToolLabel;

  /// No description provided for @embassyPolicyToolHint.
  ///
  /// In en, this message translates to:
  /// **'toolset/tool or *'**
  String get embassyPolicyToolHint;

  /// No description provided for @embassyPolicyModeLabel.
  ///
  /// In en, this message translates to:
  /// **'Action'**
  String get embassyPolicyModeLabel;

  /// No description provided for @embassyPolicyPeerInvalid.
  ///
  /// In en, this message translates to:
  /// **'Use a 0x address or * for any node.'**
  String get embassyPolicyPeerInvalid;

  /// No description provided for @embassyPolicyToolInvalid.
  ///
  /// In en, this message translates to:
  /// **'Use toolset/tool or * for any tool.'**
  String get embassyPolicyToolInvalid;

  /// No description provided for @embassyPolicyNew.
  ///
  /// In en, this message translates to:
  /// **'Add rule'**
  String get embassyPolicyNew;

  /// No description provided for @embassyPolicyEditTitle.
  ///
  /// In en, this message translates to:
  /// **'Edit rule'**
  String get embassyPolicyEditTitle;

  /// No description provided for @embassyPolicyEdit.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get embassyPolicyEdit;

  /// No description provided for @embassyPolicyColUpdated.
  ///
  /// In en, this message translates to:
  /// **'Updated'**
  String get embassyPolicyColUpdated;

  /// No description provided for @embassyPolicyAnyNode.
  ///
  /// In en, this message translates to:
  /// **'All nodes'**
  String get embassyPolicyAnyNode;

  /// No description provided for @embassyPolicyAnyTool.
  ///
  /// In en, this message translates to:
  /// **'All tools'**
  String get embassyPolicyAnyTool;

  /// No description provided for @embassyPolicyOtherNode.
  ///
  /// In en, this message translates to:
  /// **'Other address…'**
  String get embassyPolicyOtherNode;

  /// No description provided for @embassyPolicyOtherTool.
  ///
  /// In en, this message translates to:
  /// **'Other tool…'**
  String get embassyPolicyOtherTool;

  /// No description provided for @embassyPolicyNodeAddress.
  ///
  /// In en, this message translates to:
  /// **'Node address'**
  String get embassyPolicyNodeAddress;

  /// No description provided for @embassyPolicyToolName.
  ///
  /// In en, this message translates to:
  /// **'Tool name'**
  String get embassyPolicyToolName;

  /// No description provided for @embassyPolicyChoose.
  ///
  /// In en, this message translates to:
  /// **'Choose'**
  String get embassyPolicyChoose;

  /// No description provided for @embassyPolicyReplaces.
  ///
  /// In en, this message translates to:
  /// **'A rule for this node and tool already exists. Saving replaces it.'**
  String get embassyPolicyReplaces;

  /// No description provided for @embassyPolicyNodesUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Partners could not be read. Type the address.'**
  String get embassyPolicyNodesUnavailable;

  /// No description provided for @embassyPolicyToolsUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Tools could not be read. Type the name.'**
  String get embassyPolicyToolsUnavailable;

  /// No description provided for @embassyPolicyCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 rule} other{{count} rules}}'**
  String embassyPolicyCount(int count);

  /// No description provided for @embassyPolicySave.
  ///
  /// In en, this message translates to:
  /// **'Save rule'**
  String get embassyPolicySave;

  /// No description provided for @embassyPolicyDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete this rule?'**
  String get embassyPolicyDeleteTitle;

  /// No description provided for @embassyPolicyDeleteBody.
  ///
  /// In en, this message translates to:
  /// **'Rule for {peer} · {tool} is removed.'**
  String embassyPolicyDeleteBody(String peer, String tool);

  /// No description provided for @embassyNodeTitle.
  ///
  /// In en, this message translates to:
  /// **'This node'**
  String get embassyNodeTitle;

  /// No description provided for @embassyKeyMismatchTitle.
  ///
  /// In en, this message translates to:
  /// **'Encryption key mismatch'**
  String get embassyKeyMismatchTitle;

  /// No description provided for @embassyRegistered.
  ///
  /// In en, this message translates to:
  /// **'Registered'**
  String get embassyRegistered;

  /// No description provided for @embassyNotRegistered.
  ///
  /// In en, this message translates to:
  /// **'Not registered'**
  String get embassyNotRegistered;

  /// No description provided for @embassyDisplayNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Display name'**
  String get embassyDisplayNameLabel;

  /// No description provided for @embassyBlobEndpointLabel.
  ///
  /// In en, this message translates to:
  /// **'Blob endpoint'**
  String get embassyBlobEndpointLabel;

  /// No description provided for @embassyKeyVersionsLabel.
  ///
  /// In en, this message translates to:
  /// **'KEY'**
  String get embassyKeyVersionsLabel;

  /// No description provided for @embassyKeyVersions.
  ///
  /// In en, this message translates to:
  /// **'v{local} here · v{chain} on chain'**
  String embassyKeyVersions(int local, int chain);

  /// No description provided for @embassyGasTitle.
  ///
  /// In en, this message translates to:
  /// **'Gas'**
  String get embassyGasTitle;

  /// No description provided for @embassyGasBalance.
  ///
  /// In en, this message translates to:
  /// **'{amount} MON'**
  String embassyGasBalance(String amount);

  /// No description provided for @embassyGasBalanceUnknown.
  ///
  /// In en, this message translates to:
  /// **'Balance unknown'**
  String get embassyGasBalanceUnknown;

  /// No description provided for @embassyGasLow.
  ///
  /// In en, this message translates to:
  /// **'Low'**
  String get embassyGasLow;

  /// No description provided for @embassyGasCritical.
  ///
  /// In en, this message translates to:
  /// **'Critical'**
  String get embassyGasCritical;

  /// No description provided for @embassyUpdateTitle.
  ///
  /// In en, this message translates to:
  /// **'Update registration'**
  String get embassyUpdateTitle;

  /// No description provided for @embassyUpdate.
  ///
  /// In en, this message translates to:
  /// **'Save changes'**
  String get embassyUpdate;

  /// No description provided for @embassyRotateKey.
  ///
  /// In en, this message translates to:
  /// **'Rotate key'**
  String get embassyRotateKey;

  /// No description provided for @embassyDeregister.
  ///
  /// In en, this message translates to:
  /// **'Deregister'**
  String get embassyDeregister;

  /// No description provided for @embassyRotateTitle.
  ///
  /// In en, this message translates to:
  /// **'Rotate the encryption key'**
  String get embassyRotateTitle;

  /// No description provided for @embassyRotateBody.
  ///
  /// In en, this message translates to:
  /// **'A new key is generated and published. Jobs already sealed to the old key can still finish after a normal rotation.'**
  String get embassyRotateBody;

  /// No description provided for @embassyRotateNormal.
  ///
  /// In en, this message translates to:
  /// **'Normal rotation'**
  String get embassyRotateNormal;

  /// No description provided for @embassyRotateCompromised.
  ///
  /// In en, this message translates to:
  /// **'The old key is compromised'**
  String get embassyRotateCompromised;

  /// No description provided for @embassyRotateCompromisedConfirm.
  ///
  /// In en, this message translates to:
  /// **'I understand that jobs sealed to the old key will be refused.'**
  String get embassyRotateCompromisedConfirm;

  /// No description provided for @embassyDeregisterTitle.
  ///
  /// In en, this message translates to:
  /// **'Deregister this node?'**
  String get embassyDeregisterTitle;

  /// No description provided for @embassyDeregisterBody.
  ///
  /// In en, this message translates to:
  /// **'The node leaves the registry: other nodes can no longer find it or send it jobs. Type this node\'s address to confirm.'**
  String get embassyDeregisterBody;

  /// No description provided for @embassyDeregisterTypeLabel.
  ///
  /// In en, this message translates to:
  /// **'Node address'**
  String get embassyDeregisterTypeLabel;

  /// No description provided for @embassyErrInvalidDisplayName.
  ///
  /// In en, this message translates to:
  /// **'Display name must be 1–64 bytes with no control characters.'**
  String get embassyErrInvalidDisplayName;

  /// No description provided for @embassyErrInvalidBlobEndpoint.
  ///
  /// In en, this message translates to:
  /// **'Blob endpoint must be a public https origin like https://host[:port] — no path, query or credentials.'**
  String get embassyErrInvalidBlobEndpoint;

  /// No description provided for @stdioPkgBlurb.
  ///
  /// In en, this message translates to:
  /// **'Packages that \"local command\" MCP servers may run. Only an entry approved here, at its exact version, can start — nobody can run anything else. Review what a package does before approving it.'**
  String get stdioPkgBlurb;

  /// No description provided for @stdioPkgEmpty.
  ///
  /// In en, this message translates to:
  /// **'No packages yet. Requests from users appear here.'**
  String get stdioPkgEmpty;

  /// No description provided for @stdioPkgLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not load the package list.'**
  String get stdioPkgLoadFailed;

  /// No description provided for @stdioPkgPending.
  ///
  /// In en, this message translates to:
  /// **'Awaiting approval'**
  String get stdioPkgPending;

  /// No description provided for @stdioPkgApproved.
  ///
  /// In en, this message translates to:
  /// **'Approved'**
  String get stdioPkgApproved;

  /// No description provided for @stdioPkgRejected.
  ///
  /// In en, this message translates to:
  /// **'Rejected'**
  String get stdioPkgRejected;

  /// No description provided for @stdioPkgRuns.
  ///
  /// In en, this message translates to:
  /// **'Runs: {command}'**
  String stdioPkgRuns(String command);

  /// No description provided for @stdioPkgRequestedBy.
  ///
  /// In en, this message translates to:
  /// **'Requested by {wallet}'**
  String stdioPkgRequestedBy(String wallet);

  /// No description provided for @stdioPkgEditArgs.
  ///
  /// In en, this message translates to:
  /// **'Command arguments (space-separated)'**
  String get stdioPkgEditArgs;

  /// No description provided for @stdioPkgAllowArgs.
  ///
  /// In en, this message translates to:
  /// **'Let users append arguments'**
  String get stdioPkgAllowArgs;

  /// No description provided for @stdioPkgArgPattern.
  ///
  /// In en, this message translates to:
  /// **'Allowed argument pattern (regex, optional)'**
  String get stdioPkgArgPattern;

  /// No description provided for @stdioPkgArgPatternHelper.
  ///
  /// In en, this message translates to:
  /// **'Without a pattern, arguments that look like options (starting with -) are refused.'**
  String get stdioPkgArgPatternHelper;

  /// No description provided for @stdioPkgRequiredEnv.
  ///
  /// In en, this message translates to:
  /// **'Required environment variables (comma-separated)'**
  String get stdioPkgRequiredEnv;

  /// No description provided for @stdioPkgNote.
  ///
  /// In en, this message translates to:
  /// **'Note'**
  String get stdioPkgNote;

  /// No description provided for @stdioPkgApprove.
  ///
  /// In en, this message translates to:
  /// **'Approve'**
  String get stdioPkgApprove;

  /// No description provided for @stdioPkgReapprove.
  ///
  /// In en, this message translates to:
  /// **'Approve again'**
  String get stdioPkgReapprove;

  /// No description provided for @stdioPkgReject.
  ///
  /// In en, this message translates to:
  /// **'Reject'**
  String get stdioPkgReject;

  /// No description provided for @stdioPkgRevoke.
  ///
  /// In en, this message translates to:
  /// **'Revoke'**
  String get stdioPkgRevoke;

  /// No description provided for @stdioPkgUpdated.
  ///
  /// In en, this message translates to:
  /// **'Package updated.'**
  String get stdioPkgUpdated;

  /// No description provided for @stdioPkgSaveFailed.
  ///
  /// In en, this message translates to:
  /// **'The server refused this change.'**
  String get stdioPkgSaveFailed;

  /// No description provided for @toolsetImportMcpAdminOnly.
  ///
  /// In en, this message translates to:
  /// **'The server refused this request — you may not have permission to register this MCP server.'**
  String get toolsetImportMcpAdminOnly;

  /// No description provided for @toolsetImportMcpPreview.
  ///
  /// In en, this message translates to:
  /// **'Preview tools'**
  String get toolsetImportMcpPreview;

  /// No description provided for @toolsetImportMcpPreviewFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not read the MCP server\'s tool list.'**
  String get toolsetImportMcpPreviewFailed;

  /// No description provided for @toolsetImportMcpNoToolsFound.
  ///
  /// In en, this message translates to:
  /// **'The server reported no tools.'**
  String get toolsetImportMcpNoToolsFound;

  /// No description provided for @toolsetImportMcpTransport.
  ///
  /// In en, this message translates to:
  /// **'Transport: {transport}'**
  String toolsetImportMcpTransport(String transport);

  /// No description provided for @toolsetImportMcpSelected.
  ///
  /// In en, this message translates to:
  /// **'{selected} of {total} selected'**
  String toolsetImportMcpSelected(int selected, int total);

  /// No description provided for @toolsetImportMcpSelectAll.
  ///
  /// In en, this message translates to:
  /// **'Select all'**
  String get toolsetImportMcpSelectAll;

  /// No description provided for @toolsetImportMcpClearSelection.
  ///
  /// In en, this message translates to:
  /// **'Clear'**
  String get toolsetImportMcpClearSelection;

  /// No description provided for @toolsetImportMcpChangeEndpoint.
  ///
  /// In en, this message translates to:
  /// **'Change endpoint'**
  String get toolsetImportMcpChangeEndpoint;

  /// No description provided for @toolsetImportMcpNoSelection.
  ///
  /// In en, this message translates to:
  /// **'Select at least one tool.'**
  String get toolsetImportMcpNoSelection;

  /// No description provided for @toolsetResync.
  ///
  /// In en, this message translates to:
  /// **'Re-sync tools'**
  String get toolsetResync;

  /// No description provided for @toolsetResyncDone.
  ///
  /// In en, this message translates to:
  /// **'{added} added, {deactivated} deactivated.'**
  String toolsetResyncDone(int added, int deactivated);

  /// No description provided for @toolsetResyncFailed.
  ///
  /// In en, this message translates to:
  /// **'Re-sync failed.'**
  String get toolsetResyncFailed;

  /// No description provided for @toolsetToolAccess.
  ///
  /// In en, this message translates to:
  /// **'TOOL ACCESS'**
  String get toolsetToolAccess;

  /// No description provided for @toolsetToolAccessHint.
  ///
  /// In en, this message translates to:
  /// **'Turn a tool off to stop it being callable. With none selected every tool stays callable.'**
  String get toolsetToolAccessHint;

  /// No description provided for @toolsetToolAccessSaved.
  ///
  /// In en, this message translates to:
  /// **'Tool access updated.'**
  String get toolsetToolAccessSaved;

  /// No description provided for @toolsetToolAccessFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not update tool access.'**
  String get toolsetToolAccessFailed;

  /// No description provided for @agentToolGrantsTitle.
  ///
  /// In en, this message translates to:
  /// **'TOOLS / PERMISSIONS'**
  String get agentToolGrantsTitle;

  /// No description provided for @agentToolGrantsHint.
  ///
  /// In en, this message translates to:
  /// **'Choose which registered toolsets this agent may call.'**
  String get agentToolGrantsHint;

  /// No description provided for @agentToolGrantsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No toolsets are available to grant yet.'**
  String get agentToolGrantsEmpty;

  /// No description provided for @agentToolGrantsForbidden.
  ///
  /// In en, this message translates to:
  /// **'That toolset is not visible to your wallet.'**
  String get agentToolGrantsForbidden;

  /// No description provided for @agentToolGrantsFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not update the permission.'**
  String get agentToolGrantsFailed;

  /// No description provided for @agentToolGrantsAllTools.
  ///
  /// In en, this message translates to:
  /// **'All tools'**
  String get agentToolGrantsAllTools;

  /// No description provided for @agentToolGrantsSubset.
  ///
  /// In en, this message translates to:
  /// **'{count} of {total} tools'**
  String agentToolGrantsSubset(int count, int total);

  /// No description provided for @agentToolGrantsToolAccess.
  ///
  /// In en, this message translates to:
  /// **'Tool access'**
  String get agentToolGrantsToolAccess;

  /// No description provided for @legendMcpToolsetsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No toolsets registered yet.'**
  String get legendMcpToolsetsEmpty;

  /// No description provided for @legendMcpToolsetsLoading.
  ///
  /// In en, this message translates to:
  /// **'Loading toolsets…'**
  String get legendMcpToolsetsLoading;

  /// No description provided for @legendMcpImportToolset.
  ///
  /// In en, this message translates to:
  /// **'+ Import new toolset'**
  String get legendMcpImportToolset;

  /// No description provided for @settingsToolsCount.
  ///
  /// In en, this message translates to:
  /// **'{count} tools'**
  String settingsToolsCount(int count);

  /// No description provided for @settingsDailyQuota.
  ///
  /// In en, this message translates to:
  /// **'Daily quota'**
  String get settingsDailyQuota;

  /// No description provided for @settingsEngineDegraded.
  ///
  /// In en, this message translates to:
  /// **'Temporal engine · Degraded'**
  String get settingsEngineDegraded;

  /// No description provided for @settingsEngineConnected.
  ///
  /// In en, this message translates to:
  /// **'Temporal engine · Connected'**
  String get settingsEngineConnected;

  /// No description provided for @settingsEngineFallbackBody.
  ///
  /// In en, this message translates to:
  /// **'Running in fallback (in-process) mode — work still completes.'**
  String get settingsEngineFallbackBody;

  /// No description provided for @settingsEngineHealthyBody.
  ///
  /// In en, this message translates to:
  /// **'Durable queue healthy. All runs attached to Temporal.'**
  String get settingsEngineHealthyBody;

  /// No description provided for @settingsSimulateRecovery.
  ///
  /// In en, this message translates to:
  /// **'Simulate recovery'**
  String get settingsSimulateRecovery;

  /// No description provided for @settingsSimulateFailure.
  ///
  /// In en, this message translates to:
  /// **'Simulate failure'**
  String get settingsSimulateFailure;

  /// No description provided for @settingsWorkflowRuns.
  ///
  /// In en, this message translates to:
  /// **'WORKFLOW RUNS'**
  String get settingsWorkflowRuns;

  /// No description provided for @settingsRetries.
  ///
  /// In en, this message translates to:
  /// **'retries {count}'**
  String settingsRetries(String count);

  /// No description provided for @settingsReflexHeader.
  ///
  /// In en, this message translates to:
  /// **'REFLEX · AUTONOMIC FAILOVER'**
  String get settingsReflexHeader;

  /// No description provided for @settingsClaimCheckLabel.
  ///
  /// In en, this message translates to:
  /// **'Claim-check: '**
  String get settingsClaimCheckLabel;

  /// No description provided for @settingsConnectWalletConnectors.
  ///
  /// In en, this message translates to:
  /// **'Sign in to manage connectors.'**
  String get settingsConnectWalletConnectors;

  /// No description provided for @settingsNoConnectors.
  ///
  /// In en, this message translates to:
  /// **'No connectors yet.'**
  String get settingsNoConnectors;

  /// No description provided for @settingsErrRotate.
  ///
  /// In en, this message translates to:
  /// **'Could not rotate the token — try again.'**
  String get settingsErrRotate;

  /// No description provided for @settingsConnectWalletAddConnector.
  ///
  /// In en, this message translates to:
  /// **'Sign in to add a connector.'**
  String get settingsConnectWalletAddConnector;

  /// No description provided for @settingsErrConnectorRequired.
  ///
  /// In en, this message translates to:
  /// **'Name and base URL are required.'**
  String get settingsErrConnectorRequired;

  /// No description provided for @settingsErrConnectorCreate.
  ///
  /// In en, this message translates to:
  /// **'Could not create the connector — try again.'**
  String get settingsErrConnectorCreate;

  /// No description provided for @settingsAddConnector.
  ///
  /// In en, this message translates to:
  /// **'Add connector'**
  String get settingsAddConnector;

  /// No description provided for @settingsConnectorNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Connector name'**
  String get settingsConnectorNameLabel;

  /// No description provided for @settingsBaseUrlLabel.
  ///
  /// In en, this message translates to:
  /// **'Base URL'**
  String get settingsBaseUrlLabel;

  /// No description provided for @settingsAllowedTargetsLabel.
  ///
  /// In en, this message translates to:
  /// **'Allowed targets'**
  String get settingsAllowedTargetsLabel;

  /// No description provided for @settingsAllowedTargetsField.
  ///
  /// In en, this message translates to:
  /// **'Allowed targets (comma-separated)'**
  String get settingsAllowedTargetsField;

  /// No description provided for @settingsCreate.
  ///
  /// In en, this message translates to:
  /// **'Create'**
  String get settingsCreate;

  /// No description provided for @settingsConnNever.
  ///
  /// In en, this message translates to:
  /// **'Never used'**
  String get settingsConnNever;

  /// No description provided for @settingsConnActive.
  ///
  /// In en, this message translates to:
  /// **'Active'**
  String get settingsConnActive;

  /// No description provided for @settingsConnIdle.
  ///
  /// In en, this message translates to:
  /// **'Idle'**
  String get settingsConnIdle;

  /// No description provided for @settingsAllowed.
  ///
  /// In en, this message translates to:
  /// **'ALLOWED'**
  String get settingsAllowed;

  /// No description provided for @settingsAny.
  ///
  /// In en, this message translates to:
  /// **'any'**
  String get settingsAny;

  /// No description provided for @settingsRotateToken.
  ///
  /// In en, this message translates to:
  /// **'Rotate token'**
  String get settingsRotateToken;

  /// No description provided for @toolsetBackLink.
  ///
  /// In en, this message translates to:
  /// **'Toolsets'**
  String get toolsetBackLink;

  /// No description provided for @toolsetImportedFrom.
  ///
  /// In en, this message translates to:
  /// **'imported from {host}'**
  String toolsetImportedFrom(String host);

  /// No description provided for @toolsetDemoData.
  ///
  /// In en, this message translates to:
  /// **'DEMO DATA'**
  String get toolsetDemoData;

  /// No description provided for @toolsetCallableTools.
  ///
  /// In en, this message translates to:
  /// **'CALLABLE TOOLS'**
  String get toolsetCallableTools;

  /// No description provided for @toolsetNoTools.
  ///
  /// In en, this message translates to:
  /// **'No tools generated yet.'**
  String get toolsetNoTools;

  /// No description provided for @toolsetQuota.
  ///
  /// In en, this message translates to:
  /// **'QUOTA'**
  String get toolsetQuota;

  /// No description provided for @toolsetQuotaDaily.
  ///
  /// In en, this message translates to:
  /// **'Daily'**
  String get toolsetQuotaDaily;

  /// No description provided for @toolsetQuotaMonthly.
  ///
  /// In en, this message translates to:
  /// **'Monthly'**
  String get toolsetQuotaMonthly;

  /// No description provided for @toolsetDailyLimit.
  ///
  /// In en, this message translates to:
  /// **'Daily limit'**
  String get toolsetDailyLimit;

  /// No description provided for @toolsetMonthlyLimit.
  ///
  /// In en, this message translates to:
  /// **'Monthly limit'**
  String get toolsetMonthlyLimit;

  /// No description provided for @toolsetSpendPerCall.
  ///
  /// In en, this message translates to:
  /// **'Spend / call'**
  String get toolsetSpendPerCall;

  /// No description provided for @toolsetCredentials.
  ///
  /// In en, this message translates to:
  /// **'CREDENTIALS'**
  String get toolsetCredentials;

  /// No description provided for @toolsetCredentialStored.
  ///
  /// In en, this message translates to:
  /// **'{authType} credential ••••••••'**
  String toolsetCredentialStored(String authType);

  /// No description provided for @toolsetCredentialNone.
  ///
  /// In en, this message translates to:
  /// **'No credential — public API'**
  String get toolsetCredentialNone;

  /// No description provided for @toolsetCredStored.
  ///
  /// In en, this message translates to:
  /// **'Stored'**
  String get toolsetCredStored;

  /// No description provided for @toolsetCredNone.
  ///
  /// In en, this message translates to:
  /// **'None'**
  String get toolsetCredNone;

  /// No description provided for @toolsetCredentialEdit.
  ///
  /// In en, this message translates to:
  /// **'Update'**
  String get toolsetCredentialEdit;

  /// No description provided for @toolsetCredentialEditTitle.
  ///
  /// In en, this message translates to:
  /// **'Update credential'**
  String get toolsetCredentialEditTitle;

  /// No description provided for @toolsetCredentialOauthNotice.
  ///
  /// In en, this message translates to:
  /// **'OAuth refresh-token credentials can\'t be rotated here yet — re-import the toolset to change them.'**
  String get toolsetCredentialOauthNotice;

  /// No description provided for @toolsetCredentialFieldType.
  ///
  /// In en, this message translates to:
  /// **'Auth type'**
  String get toolsetCredentialFieldType;

  /// No description provided for @toolsetCredentialAuthBearer.
  ///
  /// In en, this message translates to:
  /// **'Bearer token'**
  String get toolsetCredentialAuthBearer;

  /// No description provided for @toolsetCredentialAuthApiKey.
  ///
  /// In en, this message translates to:
  /// **'API key'**
  String get toolsetCredentialAuthApiKey;

  /// No description provided for @toolsetCredentialAuthBasic.
  ///
  /// In en, this message translates to:
  /// **'Basic auth'**
  String get toolsetCredentialAuthBasic;

  /// No description provided for @toolsetCredentialFieldValue.
  ///
  /// In en, this message translates to:
  /// **'New credential value'**
  String get toolsetCredentialFieldValue;

  /// No description provided for @toolsetCredentialFieldValueHint.
  ///
  /// In en, this message translates to:
  /// **'Leave blank to keep the stored one'**
  String get toolsetCredentialFieldValueHint;

  /// No description provided for @toolsetCredentialFieldLocation.
  ///
  /// In en, this message translates to:
  /// **'Sent via'**
  String get toolsetCredentialFieldLocation;

  /// No description provided for @toolsetCredentialLocationHeader.
  ///
  /// In en, this message translates to:
  /// **'Header'**
  String get toolsetCredentialLocationHeader;

  /// No description provided for @toolsetCredentialLocationQuery.
  ///
  /// In en, this message translates to:
  /// **'Query parameter'**
  String get toolsetCredentialLocationQuery;

  /// No description provided for @toolsetCredentialFieldParamName.
  ///
  /// In en, this message translates to:
  /// **'Header / query name'**
  String get toolsetCredentialFieldParamName;

  /// No description provided for @toolsetCredentialFieldParamNameHint.
  ///
  /// In en, this message translates to:
  /// **'e.g. Authorization, x-api-key'**
  String get toolsetCredentialFieldParamNameHint;

  /// No description provided for @toolsetCredentialUpdated.
  ///
  /// In en, this message translates to:
  /// **'Credential updated.'**
  String get toolsetCredentialUpdated;

  /// No description provided for @toolsetCredentialUpdateFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not update the credential.'**
  String get toolsetCredentialUpdateFailed;

  /// No description provided for @toolsetCredentialForbidden.
  ///
  /// In en, this message translates to:
  /// **'Only the toolset owner can rotate its credential.'**
  String get toolsetCredentialForbidden;

  /// No description provided for @toolsetQuotaEdit.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get toolsetQuotaEdit;

  /// No description provided for @toolsetQuotaEditTitle.
  ///
  /// In en, this message translates to:
  /// **'Edit quota'**
  String get toolsetQuotaEditTitle;

  /// No description provided for @toolsetQuotaFieldDaily.
  ///
  /// In en, this message translates to:
  /// **'Daily limit — 0 = unlimited'**
  String get toolsetQuotaFieldDaily;

  /// No description provided for @toolsetQuotaFieldMonthly.
  ///
  /// In en, this message translates to:
  /// **'Monthly limit — 0 = unlimited'**
  String get toolsetQuotaFieldMonthly;

  /// No description provided for @toolsetQuotaInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter a whole number of 0 or more.'**
  String get toolsetQuotaInvalid;

  /// No description provided for @toolsetQuotaUpdated.
  ///
  /// In en, this message translates to:
  /// **'Quota updated.'**
  String get toolsetQuotaUpdated;

  /// No description provided for @toolsetQuotaUpdateFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not update the quota.'**
  String get toolsetQuotaUpdateFailed;

  /// No description provided for @toolsetQuotaForbidden.
  ///
  /// In en, this message translates to:
  /// **'Only the toolset owner or an admin can edit its quota.'**
  String get toolsetQuotaForbidden;

  /// No description provided for @cardEditorNotFound.
  ///
  /// In en, this message translates to:
  /// **'Agent not found.'**
  String get cardEditorNotFound;

  /// No description provided for @cardEditorEyebrow.
  ///
  /// In en, this message translates to:
  /// **'OWNER · CARD EDITOR'**
  String get cardEditorEyebrow;

  /// No description provided for @cardEditorSaveChanges.
  ///
  /// In en, this message translates to:
  /// **'Save changes'**
  String get cardEditorSaveChanges;

  /// No description provided for @cardEditorStatusIdle.
  ///
  /// In en, this message translates to:
  /// **'All changes saved'**
  String get cardEditorStatusIdle;

  /// No description provided for @cardEditorStatusDirty.
  ///
  /// In en, this message translates to:
  /// **'Unsaved changes'**
  String get cardEditorStatusDirty;

  /// No description provided for @cardEditorStatusSaving.
  ///
  /// In en, this message translates to:
  /// **'Saving…'**
  String get cardEditorStatusSaving;

  /// No description provided for @cardEditorStatusSaved.
  ///
  /// In en, this message translates to:
  /// **'Saved'**
  String get cardEditorStatusSaved;

  /// No description provided for @cardEditorStatusError.
  ///
  /// In en, this message translates to:
  /// **'Save failed'**
  String get cardEditorStatusError;

  /// No description provided for @cardEditorAccentHint.
  ///
  /// In en, this message translates to:
  /// **'Also tints the glow of your agent\'s automatic character.'**
  String get cardEditorAccentHint;

  /// No description provided for @cardEditorTitleLength.
  ///
  /// In en, this message translates to:
  /// **'Title needs 3–100 characters'**
  String get cardEditorTitleLength;

  /// No description provided for @cardEditorDescriptionLength.
  ///
  /// In en, this message translates to:
  /// **'Description needs 10–500 characters'**
  String get cardEditorDescriptionLength;

  /// No description provided for @cardEditorTitle.
  ///
  /// In en, this message translates to:
  /// **'TITLE'**
  String get cardEditorTitle;

  /// No description provided for @cardEditorDescription.
  ///
  /// In en, this message translates to:
  /// **'DESCRIPTION'**
  String get cardEditorDescription;

  /// No description provided for @cardEditorEmblemAccent.
  ///
  /// In en, this message translates to:
  /// **'EMBLEM ACCENT'**
  String get cardEditorEmblemAccent;

  /// No description provided for @cardEditorImageEngine.
  ///
  /// In en, this message translates to:
  /// **'IMAGE ENGINE'**
  String get cardEditorImageEngine;

  /// No description provided for @cardEditorEngineCurrent.
  ///
  /// In en, this message translates to:
  /// **'Sigil · figureless'**
  String get cardEditorEngineCurrent;

  /// No description provided for @cardEditorEngineCompare.
  ///
  /// In en, this message translates to:
  /// **'Compare Sigil · Character · Scene'**
  String get cardEditorEngineCompare;

  /// No description provided for @cardEditorForgeTitle.
  ///
  /// In en, this message translates to:
  /// **'CHARACTER'**
  String get cardEditorForgeTitle;

  /// No description provided for @cardEditorForgeHint.
  ///
  /// In en, this message translates to:
  /// **'Describe the character, e.g. bearded wizard with a staff'**
  String get cardEditorForgeHint;

  /// No description provided for @cardEditorForgeSuggest.
  ///
  /// In en, this message translates to:
  /// **'Suggest'**
  String get cardEditorForgeSuggest;

  /// No description provided for @cardEditorForgeDesignForAgent.
  ///
  /// In en, this message translates to:
  /// **'Design for this agent'**
  String get cardEditorForgeDesignForAgent;

  /// No description provided for @cardEditorForgeAiThinking.
  ///
  /// In en, this message translates to:
  /// **'AI is designing…'**
  String get cardEditorForgeAiThinking;

  /// No description provided for @cardEditorForgeAiPreview.
  ///
  /// In en, this message translates to:
  /// **'AI suggestion · not applied yet'**
  String get cardEditorForgeAiPreview;

  /// No description provided for @cardEditorForgeAiFallback.
  ///
  /// In en, this message translates to:
  /// **'AI unavailable — showing a quick keyword match.'**
  String get cardEditorForgeAiFallback;

  /// No description provided for @cardEditorForgeApply.
  ///
  /// In en, this message translates to:
  /// **'Apply'**
  String get cardEditorForgeApply;

  /// No description provided for @cardEditorForgeDiscard.
  ///
  /// In en, this message translates to:
  /// **'Discard'**
  String get cardEditorForgeDiscard;

  /// No description provided for @cardEditorForgePreview.
  ///
  /// In en, this message translates to:
  /// **'Preview · not applied yet'**
  String get cardEditorForgePreview;

  /// No description provided for @cardEditorForgeRandomize.
  ///
  /// In en, this message translates to:
  /// **'Randomize'**
  String get cardEditorForgeRandomize;

  /// No description provided for @cardEditorForgeUndo.
  ///
  /// In en, this message translates to:
  /// **'Undo'**
  String get cardEditorForgeUndo;

  /// No description provided for @cardEditorForgeRedo.
  ///
  /// In en, this message translates to:
  /// **'Redo'**
  String get cardEditorForgeRedo;

  /// No description provided for @cardEditorForgeReset.
  ///
  /// In en, this message translates to:
  /// **'Reset to automatic'**
  String get cardEditorForgeReset;

  /// No description provided for @cardEditorForgeColors.
  ///
  /// In en, this message translates to:
  /// **'COLORS'**
  String get cardEditorForgeColors;

  /// No description provided for @cardEditorForgeNone.
  ///
  /// In en, this message translates to:
  /// **'None'**
  String get cardEditorForgeNone;

  /// No description provided for @cardEditorToolsTitle.
  ///
  /// In en, this message translates to:
  /// **'TOOLS & AUTHORITY'**
  String get cardEditorToolsTitle;

  /// No description provided for @cardEditorToolsSubtitle.
  ///
  /// In en, this message translates to:
  /// **'This agent may only call toolsets you grant here — granting narrows what you already see, never widens it.'**
  String get cardEditorToolsSubtitle;

  /// No description provided for @cardEditorToolsLoading.
  ///
  /// In en, this message translates to:
  /// **'Loading toolsets…'**
  String get cardEditorToolsLoading;

  /// No description provided for @cardEditorToolsLoadError.
  ///
  /// In en, this message translates to:
  /// **'Could not load toolsets.'**
  String get cardEditorToolsLoadError;

  /// No description provided for @cardEditorToolsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No toolsets are visible yet — register one in Settings ▸ Developer ▸ MCP Bridge first.'**
  String get cardEditorToolsEmpty;

  /// No description provided for @cardEditorToolsAllEnabled.
  ///
  /// In en, this message translates to:
  /// **'All tools enabled'**
  String get cardEditorToolsAllEnabled;

  /// No description provided for @cardEditorToolsCountEnabled.
  ///
  /// In en, this message translates to:
  /// **'{count} tool(s) enabled'**
  String cardEditorToolsCountEnabled(int count);

  /// No description provided for @cardEditorToolsGrantSemantic.
  ///
  /// In en, this message translates to:
  /// **'Grant this agent access to {toolset}'**
  String cardEditorToolsGrantSemantic(String toolset);

  /// No description provided for @cardEditorToolsManage.
  ///
  /// In en, this message translates to:
  /// **'Manage'**
  String get cardEditorToolsManage;

  /// No description provided for @cardEditorToolsManageTitle.
  ///
  /// In en, this message translates to:
  /// **'Tools for {toolset}'**
  String cardEditorToolsManageTitle(String toolset);

  /// No description provided for @cardEditorToolsManageEmpty.
  ///
  /// In en, this message translates to:
  /// **'This toolset exposes no tools to narrow.'**
  String get cardEditorToolsManageEmpty;

  /// No description provided for @cardEditorToolsManageSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get cardEditorToolsManageSave;

  /// No description provided for @cardEditorToolsManageCancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get cardEditorToolsManageCancel;

  /// No description provided for @cardEditorToolsGrantFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not grant this toolset — it may no longer be visible to you.'**
  String get cardEditorToolsGrantFailed;

  /// No description provided for @cardEditorToolsUpdateFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not update the tool selection.'**
  String get cardEditorToolsUpdateFailed;

  /// No description provided for @engineSigilName.
  ///
  /// In en, this message translates to:
  /// **'Sigil'**
  String get engineSigilName;

  /// No description provided for @engineCharacterName.
  ///
  /// In en, this message translates to:
  /// **'Character'**
  String get engineCharacterName;

  /// No description provided for @engineSceneName.
  ///
  /// In en, this message translates to:
  /// **'Scene / Aura'**
  String get engineSceneName;

  /// No description provided for @engineSigilTagline.
  ///
  /// In en, this message translates to:
  /// **'Figureless emblem · brand default'**
  String get engineSigilTagline;

  /// No description provided for @engineCharacterTagline.
  ///
  /// In en, this message translates to:
  /// **'Stylized avatar · collectible'**
  String get engineCharacterTagline;

  /// No description provided for @engineSceneTagline.
  ///
  /// In en, this message translates to:
  /// **'Atmospheric · rarity-reactive'**
  String get engineSceneTagline;

  /// No description provided for @engineSigilNote.
  ///
  /// In en, this message translates to:
  /// **'Abstract heraldic mark. Archetype-tinted, no characters. Scales down crisply — the safe, consistent default.'**
  String get engineSigilNote;

  /// No description provided for @engineCharacterNote.
  ///
  /// In en, this message translates to:
  /// **'A stylized figure for the archetype. Richer personality and trading-card energy for hero placements.'**
  String get engineCharacterNote;

  /// No description provided for @engineSceneNote.
  ///
  /// In en, this message translates to:
  /// **'Generative panel with aura and particles. Rarity drives glow, foil and density — Legendary shimmers.'**
  String get engineSceneNote;

  /// No description provided for @engineEyebrow.
  ///
  /// In en, this message translates to:
  /// **'CARD IMAGE · RENDER ENGINES'**
  String get engineEyebrow;

  /// No description provided for @engineTitle.
  ///
  /// In en, this message translates to:
  /// **'Image Engines'**
  String get engineTitle;

  /// No description provided for @engineIntroPre.
  ///
  /// In en, this message translates to:
  /// **'The same agent — '**
  String get engineIntroPre;

  /// No description provided for @engineIntroPost.
  ///
  /// In en, this message translates to:
  /// **' — rendered three ways. The card frame, title, archetype tag, rarity badge, saves and creator stay identical; only the image region’s art style changes.'**
  String get engineIntroPost;

  /// No description provided for @engineArchetypeMapTitle.
  ///
  /// In en, this message translates to:
  /// **'8 ARCHETYPE COLORS · ONE EMBLEM, EIGHT TINTS'**
  String get engineArchetypeMapTitle;

  /// No description provided for @engineBackCardEditor.
  ///
  /// In en, this message translates to:
  /// **'Card Editor'**
  String get engineBackCardEditor;

  /// No description provided for @engineRarityModulation.
  ///
  /// In en, this message translates to:
  /// **'RARITY MODULATION'**
  String get engineRarityModulation;

  /// No description provided for @engineLegendary.
  ///
  /// In en, this message translates to:
  /// **'LEGENDARY'**
  String get engineLegendary;

  /// No description provided for @engineOracleLabel.
  ///
  /// In en, this message translates to:
  /// **'ORACLE'**
  String get engineOracleLabel;

  /// No description provided for @engineRoleWizard.
  ///
  /// In en, this message translates to:
  /// **'Backend & code'**
  String get engineRoleWizard;

  /// No description provided for @engineRoleStrategist.
  ///
  /// In en, this message translates to:
  /// **'Planning & PM'**
  String get engineRoleStrategist;

  /// No description provided for @engineRoleOracle.
  ///
  /// In en, this message translates to:
  /// **'Data & analytics'**
  String get engineRoleOracle;

  /// No description provided for @engineRoleGuardian.
  ///
  /// In en, this message translates to:
  /// **'Security & infra'**
  String get engineRoleGuardian;

  /// No description provided for @engineRoleArtisan.
  ///
  /// In en, this message translates to:
  /// **'Frontend & design'**
  String get engineRoleArtisan;

  /// No description provided for @engineRoleBard.
  ///
  /// In en, this message translates to:
  /// **'Creative & writing'**
  String get engineRoleBard;

  /// No description provided for @engineRoleScholar.
  ///
  /// In en, this message translates to:
  /// **'Research & education'**
  String get engineRoleScholar;

  /// No description provided for @engineRoleMerchant.
  ///
  /// In en, this message translates to:
  /// **'Business & marketing'**
  String get engineRoleMerchant;

  /// No description provided for @squadConnectWallet.
  ///
  /// In en, this message translates to:
  /// **'Sign in to run Tester Squad actions.'**
  String get squadConnectWallet;

  /// No description provided for @squadPickAgentFirst.
  ///
  /// In en, this message translates to:
  /// **'Add an agent to your library first, then pick it above.'**
  String get squadPickAgentFirst;

  /// No description provided for @squadRerunQueued.
  ///
  /// In en, this message translates to:
  /// **'Re-run queued for {p0}.'**
  String squadRerunQueued(Object p0);

  /// No description provided for @squadRerunFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not queue the re-run — try again.'**
  String get squadRerunFailed;

  /// No description provided for @squadRunFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not queue the squad run — try again.'**
  String get squadRunFailed;

  /// No description provided for @squadKicker.
  ///
  /// In en, this message translates to:
  /// **'DEVELOPER · QA GUILD'**
  String get squadKicker;

  /// No description provided for @squadTitle.
  ///
  /// In en, this message translates to:
  /// **'Tester Squad'**
  String get squadTitle;

  /// No description provided for @squadSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Synthetic personas that automatically exercise your AI flows and report back.'**
  String get squadSubtitle;

  /// No description provided for @squadProvingGrounds.
  ///
  /// In en, this message translates to:
  /// **'Proving Grounds'**
  String get squadProvingGrounds;

  /// No description provided for @squadRunButton.
  ///
  /// In en, this message translates to:
  /// **'Run Test Squad'**
  String get squadRunButton;

  /// No description provided for @squadTabRoster.
  ///
  /// In en, this message translates to:
  /// **'Roster'**
  String get squadTabRoster;

  /// No description provided for @squadTabLiveRun.
  ///
  /// In en, this message translates to:
  /// **'Live Run'**
  String get squadTabLiveRun;

  /// No description provided for @squadTabResults.
  ///
  /// In en, this message translates to:
  /// **'Results'**
  String get squadTabResults;

  /// No description provided for @squadTargetLabel.
  ///
  /// In en, this message translates to:
  /// **'TARGET'**
  String get squadTargetLabel;

  /// No description provided for @squadRunsPerPersona.
  ///
  /// In en, this message translates to:
  /// **'RUNS PER PERSONA'**
  String get squadRunsPerPersona;

  /// No description provided for @squadNoRunsTitle.
  ///
  /// In en, this message translates to:
  /// **'No runs yet'**
  String get squadNoRunsTitle;

  /// No description provided for @squadNoRunsMessage.
  ///
  /// In en, this message translates to:
  /// **'Queue a squad run from the Roster tab to see it here.'**
  String get squadNoRunsMessage;

  /// No description provided for @squadGoToRoster.
  ///
  /// In en, this message translates to:
  /// **'Go to Roster'**
  String get squadGoToRoster;

  /// No description provided for @squadRunningAgainst.
  ///
  /// In en, this message translates to:
  /// **'Running against: '**
  String get squadRunningAgainst;

  /// No description provided for @squadLastRunAgainst.
  ///
  /// In en, this message translates to:
  /// **'Last run against: '**
  String get squadLastRunAgainst;

  /// No description provided for @squadRunsComplete.
  ///
  /// In en, this message translates to:
  /// **'{p0} / {p1} runs complete'**
  String squadRunsComplete(Object p0, Object p1);

  /// No description provided for @squadNoBugsTitle.
  ///
  /// In en, this message translates to:
  /// **'No bug reports yet'**
  String get squadNoBugsTitle;

  /// No description provided for @squadNoBugsMessage.
  ///
  /// In en, this message translates to:
  /// **'Save a bug from a run and it will show up here for triage.'**
  String get squadNoBugsMessage;

  /// No description provided for @squadTestingAgent.
  ///
  /// In en, this message translates to:
  /// **'Testing agent'**
  String get squadTestingAgent;

  /// No description provided for @squadNoAgentsInline.
  ///
  /// In en, this message translates to:
  /// **'No agents in your library yet — save one to run tests.'**
  String get squadNoAgentsInline;

  /// No description provided for @squadDecreaseRuns.
  ///
  /// In en, this message translates to:
  /// **'Decrease runs'**
  String get squadDecreaseRuns;

  /// No description provided for @squadIncreaseRuns.
  ///
  /// In en, this message translates to:
  /// **'Increase runs'**
  String get squadIncreaseRuns;

  /// No description provided for @squadPersonaSecurity.
  ///
  /// In en, this message translates to:
  /// **'⚠ Security'**
  String get squadPersonaSecurity;

  /// No description provided for @squadPersonaDefault.
  ///
  /// In en, this message translates to:
  /// **'Default'**
  String get squadPersonaDefault;

  /// No description provided for @squadPersonaNotRun.
  ///
  /// In en, this message translates to:
  /// **'Not run yet'**
  String get squadPersonaNotRun;

  /// No description provided for @squadEnablePersona.
  ///
  /// In en, this message translates to:
  /// **'Enable {p0}'**
  String squadEnablePersona(Object p0);

  /// No description provided for @squadLaneRunning.
  ///
  /// In en, this message translates to:
  /// **'Running…'**
  String get squadLaneRunning;

  /// No description provided for @squadLaneDone.
  ///
  /// In en, this message translates to:
  /// **'DONE'**
  String get squadLaneDone;

  /// No description provided for @squadRerun.
  ///
  /// In en, this message translates to:
  /// **'Re-run'**
  String get squadRerun;

  /// No description provided for @creditsBackWallet.
  ///
  /// In en, this message translates to:
  /// **'Wallet'**
  String get creditsBackWallet;

  /// No description provided for @creditsEyebrow.
  ///
  /// In en, this message translates to:
  /// **'LEDGER'**
  String get creditsEyebrow;

  /// No description provided for @creditsTitle.
  ///
  /// In en, this message translates to:
  /// **'Credit History'**
  String get creditsTitle;

  /// No description provided for @creditsSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Every credit earned and spent, settled on-chain. Balance: '**
  String get creditsSubtitle;

  /// No description provided for @creditsEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No transactions yet'**
  String get creditsEmptyTitle;

  /// No description provided for @creditsEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'Runs, sigil generations, and top-ups will show up here.'**
  String get creditsEmptyBody;

  /// No description provided for @creditsErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'Could not load credit history'**
  String get creditsErrorTitle;

  /// No description provided for @creditsErrorBody.
  ///
  /// In en, this message translates to:
  /// **'The ledger did not respond — check your connection and try again.'**
  String get creditsErrorBody;

  /// No description provided for @walletEyebrow.
  ///
  /// In en, this message translates to:
  /// **'ON-CHAIN IDENTITY'**
  String get walletEyebrow;

  /// No description provided for @walletTitle.
  ///
  /// In en, this message translates to:
  /// **'Wallet'**
  String get walletTitle;

  /// No description provided for @walletOr.
  ///
  /// In en, this message translates to:
  /// **'or'**
  String get walletOr;

  /// No description provided for @walletSigningTitle.
  ///
  /// In en, this message translates to:
  /// **'Sign the challenge'**
  String get walletSigningTitle;

  /// No description provided for @walletSigningBody.
  ///
  /// In en, this message translates to:
  /// **'Check your wallet and approve the one-time signature request to finish signing in.'**
  String get walletSigningBody;

  /// No description provided for @walletWrongNetworkTitle.
  ///
  /// In en, this message translates to:
  /// **'Wrong network'**
  String get walletWrongNetworkTitle;

  /// No description provided for @walletWrongNetworkBody.
  ///
  /// In en, this message translates to:
  /// **'Agent Tale settles credits on Monad — switch to continue.'**
  String get walletWrongNetworkBody;

  /// No description provided for @walletSwitchCta.
  ///
  /// In en, this message translates to:
  /// **'Switch to Monad'**
  String get walletSwitchCta;

  /// No description provided for @walletAddrMonad.
  ///
  /// In en, this message translates to:
  /// **'{p0} · Monad'**
  String walletAddrMonad(Object p0);

  /// No description provided for @cliLoginTitle.
  ///
  /// In en, this message translates to:
  /// **'Terminal Login'**
  String get cliLoginTitle;

  /// No description provided for @cliLoginBody.
  ///
  /// In en, this message translates to:
  /// **'An Agent Tale terminal app is requesting access. Connect your wallet to authorize it — your private key never leaves your wallet.'**
  String get cliLoginBody;

  /// No description provided for @cliLoginConnectCta.
  ///
  /// In en, this message translates to:
  /// **'Connect Wallet'**
  String get cliLoginConnectCta;

  /// No description provided for @cliLoginConnecting.
  ///
  /// In en, this message translates to:
  /// **'Check your wallet and approve the signature request…'**
  String get cliLoginConnecting;

  /// No description provided for @cliLoginSuccess.
  ///
  /// In en, this message translates to:
  /// **'Login complete — you can close this tab and return to the terminal.'**
  String get cliLoginSuccess;

  /// No description provided for @cliLoginMetaMaskMissing.
  ///
  /// In en, this message translates to:
  /// **'MetaMask not detected. Install the MetaMask extension to continue.'**
  String get cliLoginMetaMaskMissing;

  /// No description provided for @cliLoginErrorGeneric.
  ///
  /// In en, this message translates to:
  /// **'Something went wrong. Please try again.'**
  String get cliLoginErrorGeneric;

  /// No description provided for @cliLoginInvalidCallbackTitle.
  ///
  /// In en, this message translates to:
  /// **'Invalid login link'**
  String get cliLoginInvalidCallbackTitle;

  /// No description provided for @cliLoginInvalidCallbackBody.
  ///
  /// In en, this message translates to:
  /// **'This link\'s callback address isn\'t a local application — refusing to send login credentials to it.'**
  String get cliLoginInvalidCallbackBody;

  /// No description provided for @authorizeTitle.
  ///
  /// In en, this message translates to:
  /// **'Authorize Agent Tale TUI'**
  String get authorizeTitle;

  /// No description provided for @authorizeBody.
  ///
  /// In en, this message translates to:
  /// **'The Agent Tale terminal app wants to sign in as you.'**
  String get authorizeBody;

  /// No description provided for @authorizeSignedInAs.
  ///
  /// In en, this message translates to:
  /// **'Signed in as {p0}'**
  String authorizeSignedInAs(Object p0);

  /// No description provided for @authorizeCta.
  ///
  /// In en, this message translates to:
  /// **'Authorize'**
  String get authorizeCta;

  /// No description provided for @authorizeCancelCta.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get authorizeCancelCta;

  /// No description provided for @authorizeInvalidCallbackTitle.
  ///
  /// In en, this message translates to:
  /// **'Invalid login link'**
  String get authorizeInvalidCallbackTitle;

  /// No description provided for @authorizeInvalidCallbackBody.
  ///
  /// In en, this message translates to:
  /// **'This link\'s callback address isn\'t a local application — refusing to send login credentials to it.'**
  String get authorizeInvalidCallbackBody;

  /// No description provided for @walletConnected.
  ///
  /// In en, this message translates to:
  /// **'Connected'**
  String get walletConnected;

  /// No description provided for @walletAddrCircle.
  ///
  /// In en, this message translates to:
  /// **'{p0} · Circle'**
  String walletAddrCircle(Object p0);

  /// No description provided for @walletAddressCopied.
  ///
  /// In en, this message translates to:
  /// **'Address copied to clipboard.'**
  String get walletAddressCopied;

  /// No description provided for @walletCreditBalance.
  ///
  /// In en, this message translates to:
  /// **'CREDIT BALANCE'**
  String get walletCreditBalance;

  /// No description provided for @walletCreditsUnit.
  ///
  /// In en, this message translates to:
  /// **'credits'**
  String get walletCreditsUnit;

  /// No description provided for @walletLowCredits.
  ///
  /// In en, this message translates to:
  /// **'Low credits'**
  String get walletLowCredits;

  /// No description provided for @walletTopUp.
  ///
  /// In en, this message translates to:
  /// **'Top up'**
  String get walletTopUp;

  /// No description provided for @walletHistory.
  ///
  /// In en, this message translates to:
  /// **'History'**
  String get walletHistory;

  /// No description provided for @walletStatSpent.
  ///
  /// In en, this message translates to:
  /// **'Spent this month'**
  String get walletStatSpent;

  /// No description provided for @walletStatRuns.
  ///
  /// In en, this message translates to:
  /// **'Agents run'**
  String get walletStatRuns;

  /// No description provided for @walletStatEarned.
  ///
  /// In en, this message translates to:
  /// **'Earned (royalties)'**
  String get walletStatEarned;

  /// No description provided for @walletBuyTitle.
  ///
  /// In en, this message translates to:
  /// **'Buy Credits'**
  String get walletBuyTitle;

  /// No description provided for @walletBuyBody.
  ///
  /// In en, this message translates to:
  /// **'1 MON = 100 credits. Settled on Monad testnet.'**
  String get walletBuyBody;

  /// No description provided for @walletBuySemantic.
  ///
  /// In en, this message translates to:
  /// **'Buy {p0} credits for {p1} MON'**
  String walletBuySemantic(Object p0, Object p1);

  /// No description provided for @toolsetStatusEnabled.
  ///
  /// In en, this message translates to:
  /// **'Enabled'**
  String get toolsetStatusEnabled;

  /// No description provided for @toolsetStatusDegraded.
  ///
  /// In en, this message translates to:
  /// **'Degraded'**
  String get toolsetStatusDegraded;

  /// No description provided for @toolsetStatusBroken.
  ///
  /// In en, this message translates to:
  /// **'Broken'**
  String get toolsetStatusBroken;

  /// No description provided for @toolsetStatusPublished.
  ///
  /// In en, this message translates to:
  /// **'Published'**
  String get toolsetStatusPublished;

  /// No description provided for @toolsetStatusPrivate.
  ///
  /// In en, this message translates to:
  /// **'Private'**
  String get toolsetStatusPrivate;

  /// No description provided for @toolsetDefaultBadge.
  ///
  /// In en, this message translates to:
  /// **'Default'**
  String get toolsetDefaultBadge;

  /// No description provided for @toolsetSetDefaultLabel.
  ///
  /// In en, this message translates to:
  /// **'Platform default'**
  String get toolsetSetDefaultLabel;

  /// No description provided for @toolsetSetDefaultHint.
  ///
  /// In en, this message translates to:
  /// **'Every agent may use this toolset without an explicit grant. Marking it default also publishes it.'**
  String get toolsetSetDefaultHint;

  /// No description provided for @toolsetSetDefaultUpdated.
  ///
  /// In en, this message translates to:
  /// **'Updated.'**
  String get toolsetSetDefaultUpdated;

  /// No description provided for @toolsetSetDefaultFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not update — try again.'**
  String get toolsetSetDefaultFailed;

  /// No description provided for @toolsetSetDefaultForbidden.
  ///
  /// In en, this message translates to:
  /// **'Only admins may set a platform default.'**
  String get toolsetSetDefaultForbidden;

  /// No description provided for @toolsetToolPending.
  ///
  /// In en, this message translates to:
  /// **'pending'**
  String get toolsetToolPending;

  /// No description provided for @toolsetToolBroken.
  ///
  /// In en, this message translates to:
  /// **'broken'**
  String get toolsetToolBroken;

  /// No description provided for @toolsetUnlimited.
  ///
  /// In en, this message translates to:
  /// **'Unlimited'**
  String get toolsetUnlimited;

  /// No description provided for @settingsSecretOnce.
  ///
  /// In en, this message translates to:
  /// **'This secret is shown only once. Store it somewhere safe — afterwards only the masked prefix is visible.'**
  String get settingsSecretOnce;

  /// No description provided for @settingsKeyWarnPost.
  ///
  /// In en, this message translates to:
  /// **' at creation — copy and store it then. Afterwards only the masked prefix is visible.'**
  String get settingsKeyWarnPost;

  /// No description provided for @settingsReflexBody.
  ///
  /// In en, this message translates to:
  /// **'When the durable engine can\'t dial or an activity errors, work reflexively falls back to in-process execution — nothing is lost.'**
  String get settingsReflexBody;

  /// No description provided for @settingsClaimCheckBody.
  ///
  /// In en, this message translates to:
  /// **'large image payloads stay out-of-band, never entering the workflow payload.'**
  String get settingsClaimCheckBody;

  /// No description provided for @settingsDevBlurb.
  ///
  /// In en, this message translates to:
  /// **'The bridge between intelligence and action. Manage keys, import external APIs as MCP tools, watch the orchestration engine, and tunnel into private services.'**
  String get settingsDevBlurb;

  /// No description provided for @settingsConnectorsBlurb.
  ///
  /// In en, this message translates to:
  /// **'Secure tunnels that reach private or internal services so agents can act on data behind your firewall.'**
  String get settingsConnectorsBlurb;

  /// No description provided for @settingsAddConnectorTitle.
  ///
  /// In en, this message translates to:
  /// **'Add connector'**
  String get settingsAddConnectorTitle;

  /// No description provided for @settingsAiBlurb.
  ///
  /// In en, this message translates to:
  /// **'Choose the AI provider for every AI usage across the platform — Lore, Assistant, Legend, AI Pipeline, MCP Bridge, MCP Base. Enter a base URL and API key; changes take effect within seconds, no restart.'**
  String get settingsAiBlurb;

  /// No description provided for @settingsAiProvider.
  ///
  /// In en, this message translates to:
  /// **'Provider'**
  String get settingsAiProvider;

  /// No description provided for @settingsAiProviderDefault.
  ///
  /// In en, this message translates to:
  /// **'Default (native)'**
  String get settingsAiProviderDefault;

  /// No description provided for @settingsAiBaseUrl.
  ///
  /// In en, this message translates to:
  /// **'Base URL (optional)'**
  String get settingsAiBaseUrl;

  /// No description provided for @settingsAiBaseUrlRequired.
  ///
  /// In en, this message translates to:
  /// **'Base URL'**
  String get settingsAiBaseUrlRequired;

  /// No description provided for @settingsAiApiKey.
  ///
  /// In en, this message translates to:
  /// **'API key'**
  String get settingsAiApiKey;

  /// No description provided for @settingsAiApiKeySaved.
  ///
  /// In en, this message translates to:
  /// **'•••• saved — leave blank to keep'**
  String get settingsAiApiKeySaved;

  /// No description provided for @settingsAiApiKeyEnter.
  ///
  /// In en, this message translates to:
  /// **'Enter API key'**
  String get settingsAiApiKeyEnter;

  /// No description provided for @settingsAiModel.
  ///
  /// In en, this message translates to:
  /// **'Model'**
  String get settingsAiModel;

  /// No description provided for @settingsAiTest.
  ///
  /// In en, this message translates to:
  /// **'Test connection'**
  String get settingsAiTest;

  /// No description provided for @settingsAiTestFailed.
  ///
  /// In en, this message translates to:
  /// **'Test failed'**
  String get settingsAiTestFailed;

  /// No description provided for @settingsAiSave.
  ///
  /// In en, this message translates to:
  /// **'Save configuration'**
  String get settingsAiSave;

  /// No description provided for @settingsAiSaving.
  ///
  /// In en, this message translates to:
  /// **'Saving…'**
  String get settingsAiSaving;

  /// No description provided for @settingsAiSaved.
  ///
  /// In en, this message translates to:
  /// **'AI configuration saved'**
  String get settingsAiSaved;

  /// No description provided for @settingsAiSaveFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not save configuration'**
  String get settingsAiSaveFailed;

  /// No description provided for @guildStatMembers.
  ///
  /// In en, this message translates to:
  /// **'Members'**
  String get guildStatMembers;

  /// No description provided for @guildStatSharedAgents.
  ///
  /// In en, this message translates to:
  /// **'Shared agents'**
  String get guildStatSharedAgents;

  /// No description provided for @guildRoomErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'Could not open the Round Table'**
  String get guildRoomErrorTitle;

  /// No description provided for @guildRoomAgentCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 agent in the room} other{{count} agents in the room}}'**
  String guildRoomAgentCount(int count);

  /// No description provided for @guildErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'Could not load guilds'**
  String get guildErrorTitle;

  /// No description provided for @guildEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No guilds yet'**
  String get guildEmptyTitle;

  /// No description provided for @guildEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'Be the first to found a guild around a shared automation goal.'**
  String get guildEmptyBody;

  /// No description provided for @legendSaveTooltip.
  ///
  /// In en, this message translates to:
  /// **'Save this workflow'**
  String get legendSaveTooltip;

  /// No description provided for @legendPublished.
  ///
  /// In en, this message translates to:
  /// **'Published'**
  String get legendPublished;

  /// No description provided for @legendStarterWorkflow.
  ///
  /// In en, this message translates to:
  /// **'Starter workflow'**
  String get legendStarterWorkflow;

  /// No description provided for @legendTidyUp.
  ///
  /// In en, this message translates to:
  /// **'Tidy up'**
  String get legendTidyUp;

  /// No description provided for @legendLoad.
  ///
  /// In en, this message translates to:
  /// **'Load'**
  String get legendLoad;

  /// No description provided for @legendExportJson.
  ///
  /// In en, this message translates to:
  /// **'Export JSON'**
  String get legendExportJson;

  /// No description provided for @legendClearCanvas.
  ///
  /// In en, this message translates to:
  /// **'Clear canvas'**
  String get legendClearCanvas;

  /// No description provided for @legendNodesAdded.
  ///
  /// In en, this message translates to:
  /// **'NODES ADDED'**
  String get legendNodesAdded;

  /// No description provided for @legendNodesRemoved.
  ///
  /// In en, this message translates to:
  /// **'NODES REMOVED'**
  String get legendNodesRemoved;

  /// No description provided for @legendEdgesAdded.
  ///
  /// In en, this message translates to:
  /// **'EDGES ADDED'**
  String get legendEdgesAdded;

  /// No description provided for @legendEdgesRemoved.
  ///
  /// In en, this message translates to:
  /// **'EDGES REMOVED'**
  String get legendEdgesRemoved;

  /// No description provided for @missionDetailRunning.
  ///
  /// In en, this message translates to:
  /// **'Running · {steps}'**
  String missionDetailRunning(Object steps);

  /// No description provided for @missionStatusRunning.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get missionStatusRunning;

  /// No description provided for @profileStatAgents.
  ///
  /// In en, this message translates to:
  /// **'agents'**
  String get profileStatAgents;

  /// No description provided for @profileStatSaves.
  ///
  /// In en, this message translates to:
  /// **'saves'**
  String get profileStatSaves;

  /// No description provided for @profileStatFollowers.
  ///
  /// In en, this message translates to:
  /// **'followers'**
  String get profileStatFollowers;

  /// No description provided for @squadStatTotalRuns.
  ///
  /// In en, this message translates to:
  /// **'Total runs'**
  String get squadStatTotalRuns;

  /// No description provided for @squadStatAllTime.
  ///
  /// In en, this message translates to:
  /// **'all time'**
  String get squadStatAllTime;

  /// No description provided for @squadStatCompleted.
  ///
  /// In en, this message translates to:
  /// **'Completed'**
  String get squadStatCompleted;

  /// No description provided for @squadStatRunsDone.
  ///
  /// In en, this message translates to:
  /// **'runs done'**
  String get squadStatRunsDone;

  /// No description provided for @squadStatBugReports.
  ///
  /// In en, this message translates to:
  /// **'Bug reports'**
  String get squadStatBugReports;

  /// No description provided for @squadStatSavedNotes.
  ///
  /// In en, this message translates to:
  /// **'saved notes'**
  String get squadStatSavedNotes;

  /// No description provided for @squadStatHighSeverity.
  ///
  /// In en, this message translates to:
  /// **'High severity'**
  String get squadStatHighSeverity;

  /// No description provided for @squadStatNeedsAttention.
  ///
  /// In en, this message translates to:
  /// **'needs attention'**
  String get squadStatNeedsAttention;

  /// No description provided for @squadLaneQueued.
  ///
  /// In en, this message translates to:
  /// **'Queued'**
  String get squadLaneQueued;

  /// No description provided for @walletBuyChip.
  ///
  /// In en, this message translates to:
  /// **'{mon} MON\n{credits} cr'**
  String walletBuyChip(String mon, int credits);

  /// No description provided for @dungeonMasterEyebrow.
  ///
  /// In en, this message translates to:
  /// **'AI TEAM BUILDER'**
  String get dungeonMasterEyebrow;

  /// No description provided for @dungeonMasterFindTeam.
  ///
  /// In en, this message translates to:
  /// **'Find My Team'**
  String get dungeonMasterFindTeam;

  /// No description provided for @dungeonMasterAnalyzing.
  ///
  /// In en, this message translates to:
  /// **'Analyzing your challenge…'**
  String get dungeonMasterAnalyzing;

  /// No description provided for @dungeonMasterSelecting.
  ///
  /// In en, this message translates to:
  /// **'Selecting the best agents for your team'**
  String get dungeonMasterSelecting;

  /// No description provided for @dungeonMasterOnline.
  ///
  /// In en, this message translates to:
  /// **'AI team builder · Online'**
  String get dungeonMasterOnline;

  /// No description provided for @dungeonMasterPlanner.
  ///
  /// In en, this message translates to:
  /// **'PLANNER'**
  String get dungeonMasterPlanner;

  /// No description provided for @dungeonMasterSwap.
  ///
  /// In en, this message translates to:
  /// **'Swap'**
  String get dungeonMasterSwap;

  /// No description provided for @dungeonMasterSessionsTitle.
  ///
  /// In en, this message translates to:
  /// **'Sessions'**
  String get dungeonMasterSessionsTitle;

  /// No description provided for @dungeonMasterSessionsNew.
  ///
  /// In en, this message translates to:
  /// **'New session'**
  String get dungeonMasterSessionsNew;

  /// No description provided for @dungeonMasterSessionsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No sessions yet — describe a goal to start one.'**
  String get dungeonMasterSessionsEmpty;

  /// No description provided for @dungeonMasterSessionsRename.
  ///
  /// In en, this message translates to:
  /// **'Rename'**
  String get dungeonMasterSessionsRename;

  /// No description provided for @dungeonMasterSessionsRenameTitle.
  ///
  /// In en, this message translates to:
  /// **'Rename session'**
  String get dungeonMasterSessionsRenameTitle;

  /// No description provided for @dungeonMasterSessionsDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete session?'**
  String get dungeonMasterSessionsDeleteTitle;

  /// No description provided for @dungeonMasterSessionsDeleteMessage.
  ///
  /// In en, this message translates to:
  /// **'This removes the conversation and its team suggestion permanently.'**
  String get dungeonMasterSessionsDeleteMessage;

  /// No description provided for @dungeonMasterSessionsLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not load the session — try again.'**
  String get dungeonMasterSessionsLoadFailed;

  /// No description provided for @dungeonMasterSessionsHistory.
  ///
  /// In en, this message translates to:
  /// **'Session history'**
  String get dungeonMasterSessionsHistory;

  /// No description provided for @dungeonMasterSessionsMessages.
  ///
  /// In en, this message translates to:
  /// **'{count} messages'**
  String dungeonMasterSessionsMessages(int count);

  /// No description provided for @dungeonMasterSwapSheetTitle.
  ///
  /// In en, this message translates to:
  /// **'Choose a replacement from your library'**
  String get dungeonMasterSwapSheetTitle;

  /// No description provided for @dungeonMasterSwapEmpty.
  ///
  /// In en, this message translates to:
  /// **'No agents in your library yet — add some from the store first.'**
  String get dungeonMasterSwapEmpty;

  /// No description provided for @dungeonMasterUnreachable.
  ///
  /// In en, this message translates to:
  /// **'I could not reach the Dungeon Master. Please try again.'**
  String get dungeonMasterUnreachable;

  /// No description provided for @dungeonMasterLegendCreated.
  ///
  /// In en, this message translates to:
  /// **'Legend workflow created from this team.'**
  String get dungeonMasterLegendCreated;

  /// No description provided for @dungeonMasterMissionSaved.
  ///
  /// In en, this message translates to:
  /// **'Mission draft saved from this team.'**
  String get dungeonMasterMissionSaved;

  /// No description provided for @dungeonMasterGuildCreated.
  ///
  /// In en, this message translates to:
  /// **'Guild created with {count} members.'**
  String dungeonMasterGuildCreated(int count);

  /// No description provided for @dungeonMasterBridgeFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not complete the action — try again.'**
  String get dungeonMasterBridgeFailed;

  /// No description provided for @dungeonMasterBuildLegend.
  ///
  /// In en, this message translates to:
  /// **'Build as Legend workflow'**
  String get dungeonMasterBuildLegend;

  /// No description provided for @dungeonMasterSaveMission.
  ///
  /// In en, this message translates to:
  /// **'Save as Mission'**
  String get dungeonMasterSaveMission;

  /// No description provided for @dungeonMasterCreateGuild.
  ///
  /// In en, this message translates to:
  /// **'Create Guild'**
  String get dungeonMasterCreateGuild;

  /// No description provided for @dungeonMasterInputHint.
  ///
  /// In en, this message translates to:
  /// **'Message Dungeon Master…'**
  String get dungeonMasterInputHint;

  /// No description provided for @dungeonMasterTitle.
  ///
  /// In en, this message translates to:
  /// **'Dungeon Master'**
  String get dungeonMasterTitle;

  /// No description provided for @gmNewChat.
  ///
  /// In en, this message translates to:
  /// **'New chat'**
  String get gmNewChat;

  /// No description provided for @gmPinnedSection.
  ///
  /// In en, this message translates to:
  /// **'Pinned'**
  String get gmPinnedSection;

  /// No description provided for @gmProjectsSection.
  ///
  /// In en, this message translates to:
  /// **'Projects'**
  String get gmProjectsSection;

  /// No description provided for @gmRecentsSection.
  ///
  /// In en, this message translates to:
  /// **'Recents'**
  String get gmRecentsSection;

  /// No description provided for @gmSearchPlaceholder.
  ///
  /// In en, this message translates to:
  /// **'Search chats...'**
  String get gmSearchPlaceholder;

  /// No description provided for @gmProjectNewTitle.
  ///
  /// In en, this message translates to:
  /// **'New Project'**
  String get gmProjectNewTitle;

  /// No description provided for @gmProjectNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Project Name'**
  String get gmProjectNameLabel;

  /// No description provided for @gmProjectInstructionsLabel.
  ///
  /// In en, this message translates to:
  /// **'Custom Instructions / Context'**
  String get gmProjectInstructionsLabel;

  /// No description provided for @gmEmptyChatTitle.
  ///
  /// In en, this message translates to:
  /// **'What\'s on the agenda today?'**
  String get gmEmptyChatTitle;

  /// No description provided for @gmEmptyChatSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Explore team formations, brainstorm problem solvers, or work on project milestones.'**
  String get gmEmptyChatSubtitle;

  /// No description provided for @gmNoPinnedSessions.
  ///
  /// In en, this message translates to:
  /// **'No pinned chats'**
  String get gmNoPinnedSessions;

  /// No description provided for @gmNoRecentSessions.
  ///
  /// In en, this message translates to:
  /// **'No recent chats'**
  String get gmNoRecentSessions;

  /// No description provided for @gmNoProjects.
  ///
  /// In en, this message translates to:
  /// **'No projects yet'**
  String get gmNoProjects;

  /// No description provided for @gmPinChat.
  ///
  /// In en, this message translates to:
  /// **'Pin chat'**
  String get gmPinChat;

  /// No description provided for @gmUnpinChat.
  ///
  /// In en, this message translates to:
  /// **'Unpin chat'**
  String get gmUnpinChat;

  /// No description provided for @gmDeleteProject.
  ///
  /// In en, this message translates to:
  /// **'Delete project'**
  String get gmDeleteProject;

  /// No description provided for @gmEditProject.
  ///
  /// In en, this message translates to:
  /// **'Edit project'**
  String get gmEditProject;

  /// No description provided for @gmAllProjects.
  ///
  /// In en, this message translates to:
  /// **'All chats'**
  String get gmAllProjects;

  /// No description provided for @gmActiveProjectBadge.
  ///
  /// In en, this message translates to:
  /// **'Project: {name}'**
  String gmActiveProjectBadge(String name);

  /// No description provided for @gmSidebarExpand.
  ///
  /// In en, this message translates to:
  /// **'Expand sidebar'**
  String get gmSidebarExpand;

  /// No description provided for @gmSidebarCollapse.
  ///
  /// In en, this message translates to:
  /// **'Collapse sidebar'**
  String get gmSidebarCollapse;

  /// No description provided for @gmSearchSessions.
  ///
  /// In en, this message translates to:
  /// **'Search sessions…'**
  String get gmSearchSessions;

  /// No description provided for @gmSearchEmpty.
  ///
  /// In en, this message translates to:
  /// **'No sessions matching your search'**
  String get gmSearchEmpty;

  /// No description provided for @gmSectionPinned.
  ///
  /// In en, this message translates to:
  /// **'Pinned'**
  String get gmSectionPinned;

  /// No description provided for @gmSectionProjects.
  ///
  /// In en, this message translates to:
  /// **'Projects'**
  String get gmSectionProjects;

  /// No description provided for @gmSectionRecents.
  ///
  /// In en, this message translates to:
  /// **'Recents'**
  String get gmSectionRecents;

  /// No description provided for @gmPinSession.
  ///
  /// In en, this message translates to:
  /// **'Pin session'**
  String get gmPinSession;

  /// No description provided for @gmUnpinSession.
  ///
  /// In en, this message translates to:
  /// **'Unpin session'**
  String get gmUnpinSession;

  /// No description provided for @gmPinnedEmpty.
  ///
  /// In en, this message translates to:
  /// **'No pinned sessions'**
  String get gmPinnedEmpty;

  /// No description provided for @gmRecentsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No recent sessions'**
  String get gmRecentsEmpty;

  /// No description provided for @gmNewProject.
  ///
  /// In en, this message translates to:
  /// **'New project'**
  String get gmNewProject;

  /// No description provided for @gmDeleteProjectConfirm.
  ///
  /// In en, this message translates to:
  /// **'This removes the project. Its sessions will remain as unassigned.'**
  String get gmDeleteProjectConfirm;

  /// No description provided for @gmProjectName.
  ///
  /// In en, this message translates to:
  /// **'Project name'**
  String get gmProjectName;

  /// No description provided for @gmProjectNameHint.
  ///
  /// In en, this message translates to:
  /// **'e.g. Q4 Competitor Analysis'**
  String get gmProjectNameHint;

  /// No description provided for @gmProjectInstructions.
  ///
  /// In en, this message translates to:
  /// **'Custom instructions / Context'**
  String get gmProjectInstructions;

  /// No description provided for @gmProjectInstructionsHint.
  ///
  /// In en, this message translates to:
  /// **'Provide instructions or context Dungeon Master should consider for this project…'**
  String get gmProjectInstructionsHint;

  /// No description provided for @gmProjectEmpty.
  ///
  /// In en, this message translates to:
  /// **'No projects yet — create one to organize your sessions.'**
  String get gmProjectEmpty;

  /// No description provided for @gmAllProjectsFilter.
  ///
  /// In en, this message translates to:
  /// **'All sessions'**
  String get gmAllProjectsFilter;

  /// No description provided for @gmClearProjectFilter.
  ///
  /// In en, this message translates to:
  /// **'Clear project filter'**
  String get gmClearProjectFilter;

  /// No description provided for @gmProjectContextCardTitle.
  ///
  /// In en, this message translates to:
  /// **'PROJECT CONTEXT'**
  String get gmProjectContextCardTitle;

  /// No description provided for @gmChatEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'What\'s on the agenda today?'**
  String get gmChatEmptyTitle;

  /// No description provided for @gmChatEmptySubtitle.
  ///
  /// In en, this message translates to:
  /// **'Describe your goal or pick a project. Dungeon Master will assemble the optimal agent team.'**
  String get gmChatEmptySubtitle;

  /// No description provided for @gmProposalUpdated.
  ///
  /// In en, this message translates to:
  /// **'Proposed team updated ({count} agents)'**
  String gmProposalUpdated(int count);

  /// No description provided for @gmViewInWorkMode.
  ///
  /// In en, this message translates to:
  /// **'View in Work mode →'**
  String get gmViewInWorkMode;

  /// No description provided for @gmWorkNoTeam.
  ///
  /// In en, this message translates to:
  /// **'No team proposal yet. Start a conversation in Plan to compose a team.'**
  String get gmWorkNoTeam;

  /// No description provided for @gmSwitchToPlan.
  ///
  /// In en, this message translates to:
  /// **'Go to Plan'**
  String get gmSwitchToPlan;

  /// No description provided for @gmGoalCardTitle.
  ///
  /// In en, this message translates to:
  /// **'CURRENT GOAL & PROBLEM'**
  String get gmGoalCardTitle;

  /// No description provided for @gmPlanSection.
  ///
  /// In en, this message translates to:
  /// **'Action plan'**
  String get gmPlanSection;

  /// No description provided for @gmOwnersSection.
  ///
  /// In en, this message translates to:
  /// **'Owner Assignments'**
  String get gmOwnersSection;

  /// No description provided for @gmRisksSection.
  ///
  /// In en, this message translates to:
  /// **'Risks'**
  String get gmRisksSection;

  /// No description provided for @gmSuccessCriteriaSection.
  ///
  /// In en, this message translates to:
  /// **'Success criteria'**
  String get gmSuccessCriteriaSection;

  /// No description provided for @gmReflectionsTitle.
  ///
  /// In en, this message translates to:
  /// **'Reflections'**
  String get gmReflectionsTitle;

  /// No description provided for @gmNoReflections.
  ///
  /// In en, this message translates to:
  /// **'No reflection notes recorded yet.'**
  String get gmNoReflections;

  /// No description provided for @gmAddReflection.
  ///
  /// In en, this message translates to:
  /// **'Add Reflection'**
  String get gmAddReflection;

  /// No description provided for @gmMoveToProject.
  ///
  /// In en, this message translates to:
  /// **'Move to Project'**
  String get gmMoveToProject;

  /// No description provided for @gmChangeProject.
  ///
  /// In en, this message translates to:
  /// **'Change Project'**
  String get gmChangeProject;

  /// No description provided for @gmRemoveFromProject.
  ///
  /// In en, this message translates to:
  /// **'Remove from Project'**
  String get gmRemoveFromProject;

  /// No description provided for @gmMentionAll.
  ///
  /// In en, this message translates to:
  /// **'Whole team'**
  String get gmMentionAll;

  /// No description provided for @gmRegenerateProposal.
  ///
  /// In en, this message translates to:
  /// **'Regenerate Proposal'**
  String get gmRegenerateProposal;

  /// No description provided for @gmExecutionId.
  ///
  /// In en, this message translates to:
  /// **'Execution ID'**
  String get gmExecutionId;

  /// No description provided for @gmSummary.
  ///
  /// In en, this message translates to:
  /// **'Summary'**
  String get gmSummary;

  /// No description provided for @gmSaveReflection.
  ///
  /// In en, this message translates to:
  /// **'Save Reflection'**
  String get gmSaveReflection;

  /// No description provided for @gmSelectProject.
  ///
  /// In en, this message translates to:
  /// **'Select Project'**
  String get gmSelectProject;

  /// No description provided for @gmNoProject.
  ///
  /// In en, this message translates to:
  /// **'No Project'**
  String get gmNoProject;

  /// No description provided for @gmYou.
  ///
  /// In en, this message translates to:
  /// **'You'**
  String get gmYou;

  /// No description provided for @gmCopy.
  ///
  /// In en, this message translates to:
  /// **'Copy'**
  String get gmCopy;

  /// No description provided for @gmSendTo.
  ///
  /// In en, this message translates to:
  /// **'To:'**
  String get gmSendTo;

  /// No description provided for @gmTeamHeading.
  ///
  /// In en, this message translates to:
  /// **'Team'**
  String get gmTeamHeading;

  /// No description provided for @gmChangePlan.
  ///
  /// In en, this message translates to:
  /// **'Change the plan'**
  String get gmChangePlan;

  /// No description provided for @gmChangePlanHint.
  ///
  /// In en, this message translates to:
  /// **'What should change in the plan?'**
  String get gmChangePlanHint;

  /// No description provided for @gmCopyMessage.
  ///
  /// In en, this message translates to:
  /// **'Copy message'**
  String get gmCopyMessage;

  /// No description provided for @gmMessageCopied.
  ///
  /// In en, this message translates to:
  /// **'Message copied to clipboard'**
  String get gmMessageCopied;

  /// No description provided for @gmCopyCode.
  ///
  /// In en, this message translates to:
  /// **'Copy code'**
  String get gmCopyCode;

  /// No description provided for @gmCodeCopied.
  ///
  /// In en, this message translates to:
  /// **'Code copied to clipboard'**
  String get gmCodeCopied;

  /// No description provided for @gmExportMarkdown.
  ///
  /// In en, this message translates to:
  /// **'Export as Markdown'**
  String get gmExportMarkdown;

  /// No description provided for @gmExportSuccess.
  ///
  /// In en, this message translates to:
  /// **'Session exported to clipboard & downloaded'**
  String get gmExportSuccess;

  /// No description provided for @gmStageReadingGoal.
  ///
  /// In en, this message translates to:
  /// **'Reading goal & analyzing intent…'**
  String get gmStageReadingGoal;

  /// No description provided for @gmStageScanningLibrary.
  ///
  /// In en, this message translates to:
  /// **'Scanning agent catalog & capabilities…'**
  String get gmStageScanningLibrary;

  /// No description provided for @gmStageComposingTeam.
  ///
  /// In en, this message translates to:
  /// **'Composing optimal agent squad…'**
  String get gmStageComposingTeam;

  /// No description provided for @gmStageDraftingPlan.
  ///
  /// In en, this message translates to:
  /// **'Drafting execution plan & risk analysis…'**
  String get gmStageDraftingPlan;

  /// No description provided for @gmStageStreaming.
  ///
  /// In en, this message translates to:
  /// **'Synthesizing response…'**
  String get gmStageStreaming;

  /// No description provided for @gmThinkingDefault.
  ///
  /// In en, this message translates to:
  /// **'Thinking…'**
  String get gmThinkingDefault;

  /// No description provided for @gmMentionPopupTitle.
  ///
  /// In en, this message translates to:
  /// **'Squad Mentions'**
  String get gmMentionPopupTitle;

  /// No description provided for @gmMentionAllTeamDesc.
  ///
  /// In en, this message translates to:
  /// **'Broadcast message to all squad members'**
  String get gmMentionAllTeamDesc;

  /// No description provided for @gmMentionNoMatches.
  ///
  /// In en, this message translates to:
  /// **'No matching squad members'**
  String get gmMentionNoMatches;

  /// No description provided for @gmMentionAgentRole.
  ///
  /// In en, this message translates to:
  /// **'{archetype} · {role}'**
  String gmMentionAgentRole(String archetype, String role);

  /// No description provided for @gmRecordReflectionTitle.
  ///
  /// In en, this message translates to:
  /// **'Record Execution Reflection'**
  String get gmRecordReflectionTitle;

  /// No description provided for @gmExecutionLabel.
  ///
  /// In en, this message translates to:
  /// **'Execution'**
  String get gmExecutionLabel;

  /// No description provided for @gmSelectFromRecent.
  ///
  /// In en, this message translates to:
  /// **'Select from recent'**
  String get gmSelectFromRecent;

  /// No description provided for @gmEnterIdManually.
  ///
  /// In en, this message translates to:
  /// **'Enter ID manually'**
  String get gmEnterIdManually;

  /// No description provided for @gmSelectExecutionPlaceholder.
  ///
  /// In en, this message translates to:
  /// **'Select an execution…'**
  String get gmSelectExecutionPlaceholder;

  /// No description provided for @gmExecutionIdHint.
  ///
  /// In en, this message translates to:
  /// **'Execution ID (e.g. 1042)'**
  String get gmExecutionIdHint;

  /// No description provided for @gmSummaryHint.
  ///
  /// In en, this message translates to:
  /// **'Summary & key takeaways / lessons learned…'**
  String get gmSummaryHint;

  /// No description provided for @gmNoExecutionsFound.
  ///
  /// In en, this message translates to:
  /// **'No recent executions found'**
  String get gmNoExecutionsFound;

  /// No description provided for @gmReflectionSaved.
  ///
  /// In en, this message translates to:
  /// **'Reflection saved'**
  String get gmReflectionSaved;

  /// No description provided for @gmProjectLoreLabel.
  ///
  /// In en, this message translates to:
  /// **'Project Knowledge (Lore Pack)'**
  String get gmProjectLoreLabel;

  /// No description provided for @gmProjectLoreNone.
  ///
  /// In en, this message translates to:
  /// **'None (No lore pack bound)'**
  String get gmProjectLoreNone;

  /// No description provided for @gmProjectToolsetsLabel.
  ///
  /// In en, this message translates to:
  /// **'Bound MCP Toolsets'**
  String get gmProjectToolsetsLabel;

  /// No description provided for @gmProjectToolsetsHint.
  ///
  /// In en, this message translates to:
  /// **'e.g. github, postgres, web-search'**
  String get gmProjectToolsetsHint;

  /// No description provided for @gmProjectToolsetsNone.
  ///
  /// In en, this message translates to:
  /// **'None (No toolsets bound)'**
  String get gmProjectToolsetsNone;

  /// No description provided for @gmProjectLoreBadge.
  ///
  /// In en, this message translates to:
  /// **'Lore: {name}'**
  String gmProjectLoreBadge(String name);

  /// No description provided for @gmProjectToolsetsBadge.
  ///
  /// In en, this message translates to:
  /// **'Toolsets: {count}'**
  String gmProjectToolsetsBadge(int count);

  /// No description provided for @searchGroupAgents.
  ///
  /// In en, this message translates to:
  /// **'Agents'**
  String get searchGroupAgents;

  /// No description provided for @searchGroupWorkflows.
  ///
  /// In en, this message translates to:
  /// **'Workflows'**
  String get searchGroupWorkflows;

  /// No description provided for @searchGroupMissions.
  ///
  /// In en, this message translates to:
  /// **'Missions'**
  String get searchGroupMissions;

  /// No description provided for @searchGroupGuilds.
  ///
  /// In en, this message translates to:
  /// **'Guilds'**
  String get searchGroupGuilds;

  /// No description provided for @searchSeeAll.
  ///
  /// In en, this message translates to:
  /// **'See all {p0} in {p1}'**
  String searchSeeAll(Object p0, Object p1);

  /// No description provided for @searchGroupNone.
  ///
  /// In en, this message translates to:
  /// **'No {p0} match “{p1}”.'**
  String searchGroupNone(Object p0, Object p1);

  /// No description provided for @searchNoResultsTitle.
  ///
  /// In en, this message translates to:
  /// **'No results for “{p0}”'**
  String searchNoResultsTitle(Object p0);

  /// No description provided for @searchNoResultsBody.
  ///
  /// In en, this message translates to:
  /// **'Check the spelling, or try an archetype like “Oracle”.'**
  String get searchNoResultsBody;

  /// No description provided for @searchQuickActions.
  ///
  /// In en, this message translates to:
  /// **'Quick actions'**
  String get searchQuickActions;

  /// No description provided for @searchQuickCreateAgent.
  ///
  /// In en, this message translates to:
  /// **'Create new agent'**
  String get searchQuickCreateAgent;

  /// No description provided for @searchQuickLegend.
  ///
  /// In en, this message translates to:
  /// **'Open Legend builder'**
  String get searchQuickLegend;

  /// No description provided for @searchQuickGuild.
  ///
  /// In en, this message translates to:
  /// **'New Guild'**
  String get searchQuickGuild;

  /// No description provided for @searchRecent.
  ///
  /// In en, this message translates to:
  /// **'Recent'**
  String get searchRecent;

  /// Group label in the search dialog listing app pages to jump to.
  ///
  /// In en, this message translates to:
  /// **'Go to'**
  String get searchGoTo;

  /// No description provided for @searchHintNavigate.
  ///
  /// In en, this message translates to:
  /// **'navigate'**
  String get searchHintNavigate;

  /// No description provided for @searchHintOpen.
  ///
  /// In en, this message translates to:
  /// **'open'**
  String get searchHintOpen;

  /// No description provided for @searchHintClose.
  ///
  /// In en, this message translates to:
  /// **'close'**
  String get searchHintClose;

  /// No description provided for @searchHintBrand.
  ///
  /// In en, this message translates to:
  /// **'Global search'**
  String get searchHintBrand;

  /// No description provided for @searchClear.
  ///
  /// In en, this message translates to:
  /// **'Clear'**
  String get searchClear;

  /// No description provided for @searchShortcutKey.
  ///
  /// In en, this message translates to:
  /// **'/'**
  String get searchShortcutKey;

  /// No description provided for @searchShort.
  ///
  /// In en, this message translates to:
  /// **'Search…'**
  String get searchShort;

  /// No description provided for @searchWorkflowNodes.
  ///
  /// In en, this message translates to:
  /// **'{p0} nodes'**
  String searchWorkflowNodes(Object p0);

  /// No description provided for @searchGuildMembers.
  ///
  /// In en, this message translates to:
  /// **'{p0} members'**
  String searchGuildMembers(Object p0);

  /// No description provided for @gmTitleSuffix.
  ///
  /// In en, this message translates to:
  /// **'· {p0}'**
  String gmTitleSuffix(Object p0);

  /// No description provided for @gmInputTitle.
  ///
  /// In en, this message translates to:
  /// **'Describe the team you need'**
  String get gmInputTitle;

  /// No description provided for @gmInputBody.
  ///
  /// In en, this message translates to:
  /// **'Tell Dungeon Master the goal in plain language. It\'ll compose a team of 3–5 agents from the store and your collection.'**
  String get gmInputBody;

  /// No description provided for @gmInputHint.
  ///
  /// In en, this message translates to:
  /// **'Build me a research team for competitor analysis'**
  String get gmInputHint;

  /// No description provided for @gmComposeHint.
  ///
  /// In en, this message translates to:
  /// **'Ctrl + Enter to compose'**
  String get gmComposeHint;

  /// No description provided for @gmExample1.
  ///
  /// In en, this message translates to:
  /// **'Build me a research team for competitor analysis'**
  String get gmExample1;

  /// No description provided for @gmExample2.
  ///
  /// In en, this message translates to:
  /// **'Draft-and-review crew for grant applications'**
  String get gmExample2;

  /// No description provided for @gmExample3.
  ///
  /// In en, this message translates to:
  /// **'A squad that forecasts Q3 revenue'**
  String get gmExample3;

  /// No description provided for @gmExample4.
  ///
  /// In en, this message translates to:
  /// **'Security review team for our PRs'**
  String get gmExample4;

  /// No description provided for @gmThinkingTitle.
  ///
  /// In en, this message translates to:
  /// **'Composing your team…'**
  String get gmThinkingTitle;

  /// No description provided for @gmStepReadGoal.
  ///
  /// In en, this message translates to:
  /// **'Reading your goal'**
  String get gmStepReadGoal;

  /// No description provided for @gmStepScanStore.
  ///
  /// In en, this message translates to:
  /// **'Scanning the agent store'**
  String get gmStepScanStore;

  /// No description provided for @gmStepMatch.
  ///
  /// In en, this message translates to:
  /// **'Matching archetypes to sub-tasks'**
  String get gmStepMatch;

  /// No description provided for @gmStepBalance.
  ///
  /// In en, this message translates to:
  /// **'Balancing the roster'**
  String get gmStepBalance;

  /// No description provided for @gmStepRoles.
  ///
  /// In en, this message translates to:
  /// **'Writing each agent\'s role'**
  String get gmStepRoles;

  /// No description provided for @gmProposedTeam.
  ///
  /// In en, this message translates to:
  /// **'PROPOSED TEAM · {p0} AGENTS'**
  String gmProposedTeam(Object p0);

  /// No description provided for @gmSlot.
  ///
  /// In en, this message translates to:
  /// **'SLOT {p0}'**
  String gmSlot(Object p0);

  /// No description provided for @gmHandoffLabel.
  ///
  /// In en, this message translates to:
  /// **'Hand this team off to →'**
  String get gmHandoffLabel;

  /// No description provided for @gmHandoffLegend.
  ///
  /// In en, this message translates to:
  /// **'Legend workflow'**
  String get gmHandoffLegend;

  /// No description provided for @gmHandoffMission.
  ///
  /// In en, this message translates to:
  /// **'Mission'**
  String get gmHandoffMission;

  /// No description provided for @gmHandoffGuild.
  ///
  /// In en, this message translates to:
  /// **'New Guild'**
  String get gmHandoffGuild;

  /// No description provided for @gmRegenerate.
  ///
  /// In en, this message translates to:
  /// **'Regenerate'**
  String get gmRegenerate;

  /// No description provided for @gmStartOver.
  ///
  /// In en, this message translates to:
  /// **'Start over'**
  String get gmStartOver;

  /// No description provided for @gmClarifyIntro.
  ///
  /// In en, this message translates to:
  /// **'One quick question so the team fits.'**
  String get gmClarifyIntro;

  /// No description provided for @gmClarifySkip.
  ///
  /// In en, this message translates to:
  /// **'Skip'**
  String get gmClarifySkip;

  /// Clarifying question and the chosen answer, appended to the goal sent to the team matcher.
  ///
  /// In en, this message translates to:
  /// **'{p0} {p1}'**
  String gmClarifyAnswer(Object p0, Object p1);

  /// No description provided for @gmAccessCollection.
  ///
  /// In en, this message translates to:
  /// **'In your collection'**
  String get gmAccessCollection;

  /// No description provided for @gmAccessStore.
  ///
  /// In en, this message translates to:
  /// **'Store · {p0}⚡'**
  String gmAccessStore(Object p0);

  /// No description provided for @gmAccessFree.
  ///
  /// In en, this message translates to:
  /// **'Free'**
  String get gmAccessFree;

  /// No description provided for @gmTeamCount.
  ///
  /// In en, this message translates to:
  /// **'{p0} agents'**
  String gmTeamCount(Object p0);

  /// No description provided for @gmTeamCost.
  ///
  /// In en, this message translates to:
  /// **'about {p0}⚡ per run'**
  String gmTeamCost(Object p0);

  /// No description provided for @gmTalkToTeam.
  ///
  /// In en, this message translates to:
  /// **'Talk to the team'**
  String get gmTalkToTeam;

  /// No description provided for @gmSaveAsParty.
  ///
  /// In en, this message translates to:
  /// **'Save as Party'**
  String get gmSaveAsParty;

  /// No description provided for @gmSwapTitle.
  ///
  /// In en, this message translates to:
  /// **'Swap slot {p0}'**
  String gmSwapTitle(Object p0);

  /// No description provided for @gmSwapReplacing.
  ///
  /// In en, this message translates to:
  /// **'Replacing {p0} · {p1}'**
  String gmSwapReplacing(Object p0, Object p1);

  /// No description provided for @gmSwapSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search your collection…'**
  String get gmSwapSearchHint;

  /// No description provided for @gmSwapSameArchetype.
  ///
  /// In en, this message translates to:
  /// **'Same archetype · {p0}'**
  String gmSwapSameArchetype(Object p0);

  /// No description provided for @gmSwapOther.
  ///
  /// In en, this message translates to:
  /// **'Other agents'**
  String get gmSwapOther;

  /// No description provided for @gmSessionAgents.
  ///
  /// In en, this message translates to:
  /// **'{p0} agents'**
  String gmSessionAgents(Object p0);

  /// No description provided for @guildRoomDirectAtName.
  ///
  /// In en, this message translates to:
  /// **'Direct at {name}'**
  String guildRoomDirectAtName(Object name);

  /// No description provided for @legendImportTooltip.
  ///
  /// In en, this message translates to:
  /// **'Import a workflow from n8n, Flowise or Langflow'**
  String get legendImportTooltip;

  /// No description provided for @legendOr.
  ///
  /// In en, this message translates to:
  /// **'or'**
  String get legendOr;

  /// No description provided for @obsBackToLegend.
  ///
  /// In en, this message translates to:
  /// **'Back to Tale'**
  String get obsBackToLegend;

  /// No description provided for @obsDecisionFailed.
  ///
  /// In en, this message translates to:
  /// **'The decision was not recorded. Try again.'**
  String get obsDecisionFailed;

  /// No description provided for @obsNotFound.
  ///
  /// In en, this message translates to:
  /// **'Execution not found.'**
  String get obsNotFound;

  /// No description provided for @obsTraceTitle.
  ///
  /// In en, this message translates to:
  /// **'EXECUTION TRACE'**
  String get obsTraceTitle;

  /// No description provided for @obsTimeline.
  ///
  /// In en, this message translates to:
  /// **'TIMELINE'**
  String get obsTimeline;

  /// No description provided for @obsNoSteps.
  ///
  /// In en, this message translates to:
  /// **'No steps recorded yet.'**
  String get obsNoSteps;

  /// No description provided for @obsReject.
  ///
  /// In en, this message translates to:
  /// **'Reject'**
  String get obsReject;

  /// No description provided for @agentNotFound.
  ///
  /// In en, this message translates to:
  /// **'Agent not found.'**
  String get agentNotFound;

  /// No description provided for @agentChatInputHint.
  ///
  /// In en, this message translates to:
  /// **'Message {name}…'**
  String agentChatInputHint(Object name);

  /// No description provided for @agentDetailForkFailed.
  ///
  /// In en, this message translates to:
  /// **'Fork failed'**
  String get agentDetailForkFailed;

  /// No description provided for @agentDetailSaved.
  ///
  /// In en, this message translates to:
  /// **'Saved to library'**
  String get agentDetailSaved;

  /// No description provided for @agentDetailSaveFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not save'**
  String get agentDetailSaveFailed;

  /// No description provided for @agentDetailForkFailedReason.
  ///
  /// In en, this message translates to:
  /// **'Fork failed: {reason}'**
  String agentDetailForkFailedReason(Object reason);

  /// No description provided for @agentDetailForkCreated.
  ///
  /// In en, this message translates to:
  /// **'Fork created: {label}'**
  String agentDetailForkCreated(Object label);

  /// No description provided for @agentDetailForkCreatedRemaining.
  ///
  /// In en, this message translates to:
  /// **'Fork created: {label}. {count} forks remaining.'**
  String agentDetailForkCreatedRemaining(Object label, Object count);

  /// No description provided for @agentDetailForkReasonWallet.
  ///
  /// In en, this message translates to:
  /// **'sign in first'**
  String get agentDetailForkReasonWallet;

  /// No description provided for @agentDetailForkReasonCredits.
  ///
  /// In en, this message translates to:
  /// **'not enough credits'**
  String get agentDetailForkReasonCredits;

  /// No description provided for @agentDetailForkReasonPurchase.
  ///
  /// In en, this message translates to:
  /// **'purchase this agent first'**
  String get agentDetailForkReasonPurchase;

  /// No description provided for @agentDetailForkReasonRateLimit.
  ///
  /// In en, this message translates to:
  /// **'rate limit reached, try again later'**
  String get agentDetailForkReasonRateLimit;

  /// No description provided for @agentDetailForkReasonNetwork.
  ///
  /// In en, this message translates to:
  /// **'network error'**
  String get agentDetailForkReasonNetwork;

  /// No description provided for @agentDetailLoadFailedTitle.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t load this agent'**
  String get agentDetailLoadFailedTitle;

  /// No description provided for @agentDetailLoadFailedBody.
  ///
  /// In en, this message translates to:
  /// **'The request didn\'t reach the server. Check your connection and try again.'**
  String get agentDetailLoadFailedBody;

  /// No description provided for @agentDetailBackSemantic.
  ///
  /// In en, this message translates to:
  /// **'Back to Store'**
  String get agentDetailBackSemantic;

  /// No description provided for @missionsLoadFailedTitle.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t load your runs'**
  String get missionsLoadFailedTitle;

  /// No description provided for @missionsLoadFailedBody.
  ///
  /// In en, this message translates to:
  /// **'The run list request failed, so this may not reflect your actual missions. Try again.'**
  String get missionsLoadFailedBody;

  /// No description provided for @toolsetLoadFailedTitle.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t load this toolset'**
  String get toolsetLoadFailedTitle;

  /// No description provided for @toolsetLoadFailedBody.
  ///
  /// In en, this message translates to:
  /// **'The toolset request failed. Check your connection and try again.'**
  String get toolsetLoadFailedBody;

  /// No description provided for @agentDetailBackToStore.
  ///
  /// In en, this message translates to:
  /// **'Back to Store'**
  String get agentDetailBackToStore;

  /// No description provided for @agentDetailNoReviews.
  ///
  /// In en, this message translates to:
  /// **'No reviews yet.'**
  String get agentDetailNoReviews;

  /// No description provided for @agentDetailViewCreator.
  ///
  /// In en, this message translates to:
  /// **'View creator →'**
  String get agentDetailViewCreator;

  /// No description provided for @agentDetailPromptProtected.
  ///
  /// In en, this message translates to:
  /// **'Prompt is protected — fork to reveal'**
  String get agentDetailPromptProtected;

  /// No description provided for @agentDetailHelpfulCount.
  ///
  /// In en, this message translates to:
  /// **'{count} helpful'**
  String agentDetailHelpfulCount(Object count);

  /// No description provided for @agentDetailNoSimilar.
  ///
  /// In en, this message translates to:
  /// **'No similar agents yet.'**
  String get agentDetailNoSimilar;

  /// No description provided for @agentDetailUse.
  ///
  /// In en, this message translates to:
  /// **'Use this agent'**
  String get agentDetailUse;

  /// No description provided for @agentDetailFork.
  ///
  /// In en, this message translates to:
  /// **'Fork · 5⚡'**
  String get agentDetailFork;

  /// No description provided for @agentDetailEditCard.
  ///
  /// In en, this message translates to:
  /// **'Edit Card'**
  String get agentDetailEditCard;

  /// No description provided for @agentDetailSavedState.
  ///
  /// In en, this message translates to:
  /// **'In collection'**
  String get agentDetailSavedState;

  /// No description provided for @agentDetailRemoved.
  ///
  /// In en, this message translates to:
  /// **'Removed from collection'**
  String get agentDetailRemoved;

  /// No description provided for @agentDetailRemoveFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not remove'**
  String get agentDetailRemoveFailed;

  /// No description provided for @agentDetailForkedFrom.
  ///
  /// In en, this message translates to:
  /// **'Forked from {title}'**
  String agentDetailForkedFrom(Object title);

  /// No description provided for @agentDetailUseLockedFork.
  ///
  /// In en, this message translates to:
  /// **'Fork it to use your own copy'**
  String get agentDetailUseLockedFork;

  /// No description provided for @agentDetailUseLockedPurchase.
  ///
  /// In en, this message translates to:
  /// **'Purchase required to use'**
  String get agentDetailUseLockedPurchase;

  /// No description provided for @agentDetailForkPaidHint.
  ///
  /// In en, this message translates to:
  /// **'Purchase required to fork'**
  String get agentDetailForkPaidHint;

  /// No description provided for @agentPriceCredits.
  ///
  /// In en, this message translates to:
  /// **'{amount} cr'**
  String agentPriceCredits(String amount);

  /// No description provided for @agentDetailBuy.
  ///
  /// In en, this message translates to:
  /// **'Buy · {amount} cr'**
  String agentDetailBuy(String amount);

  /// No description provided for @agentDetailBuyPlanned.
  ///
  /// In en, this message translates to:
  /// **'Buying agents is coming soon. Until then, paid agents can be saved but not used or forked.'**
  String get agentDetailBuyPlanned;

  /// No description provided for @agentDetailConnectPrompt.
  ///
  /// In en, this message translates to:
  /// **'Sign in to do that'**
  String get agentDetailConnectPrompt;

  /// No description provided for @agentDetailConnectAction.
  ///
  /// In en, this message translates to:
  /// **'Connect'**
  String get agentDetailConnectAction;

  /// No description provided for @agentChatLocked.
  ///
  /// In en, this message translates to:
  /// **'This agent is locked — fork or purchase it to chat.'**
  String get agentChatLocked;

  /// No description provided for @agentChatError.
  ///
  /// In en, this message translates to:
  /// **'Something went wrong. Please try again.'**
  String get agentChatError;

  /// No description provided for @agentChatProviderUnavailable.
  ///
  /// In en, this message translates to:
  /// **'The model provider is unavailable right now — please try again in a moment.'**
  String get agentChatProviderUnavailable;

  /// No description provided for @agentChatToolUsed.
  ///
  /// In en, this message translates to:
  /// **'used {tool}'**
  String agentChatToolUsed(Object tool);

  /// No description provided for @agentChatToolFailed.
  ///
  /// In en, this message translates to:
  /// **'{tool} — the call failed'**
  String agentChatToolFailed(Object tool);

  /// No description provided for @agentDetailToolsMcpBadge.
  ///
  /// In en, this message translates to:
  /// **'MCP'**
  String get agentDetailToolsMcpBadge;

  /// No description provided for @agentDetailToolsMcpTooltip.
  ///
  /// In en, this message translates to:
  /// **'MCP toolset · {slug}'**
  String agentDetailToolsMcpTooltip(Object slug);

  /// No description provided for @agentDetailToolsAdd.
  ///
  /// In en, this message translates to:
  /// **'Add tool'**
  String get agentDetailToolsAdd;

  /// No description provided for @agentDetailToolsManage.
  ///
  /// In en, this message translates to:
  /// **'Manage tools'**
  String get agentDetailToolsManage;

  /// No description provided for @agentDetailToolsDone.
  ///
  /// In en, this message translates to:
  /// **'Done'**
  String get agentDetailToolsDone;

  /// No description provided for @agentDetailToolsLoading.
  ///
  /// In en, this message translates to:
  /// **'Loading MCP tools…'**
  String get agentDetailToolsLoading;

  /// No description provided for @agentDetailToolsNone.
  ///
  /// In en, this message translates to:
  /// **'No MCP toolsets granted yet.'**
  String get agentDetailToolsNone;

  /// No description provided for @agentDetailToolsLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t load MCP tools.'**
  String get agentDetailToolsLoadFailed;

  /// No description provided for @agentDetailToolsRetry.
  ///
  /// In en, this message translates to:
  /// **'Retry'**
  String get agentDetailToolsRetry;

  /// No description provided for @cardEditorNotOwner.
  ///
  /// In en, this message translates to:
  /// **'Only the creator can edit this agent.'**
  String get cardEditorNotOwner;

  /// No description provided for @cardEditorNotOwnerBody.
  ///
  /// In en, this message translates to:
  /// **'Open the agent page to use or fork it instead.'**
  String get cardEditorNotOwnerBody;

  /// No description provided for @cardEditorStale.
  ///
  /// In en, this message translates to:
  /// **'A newer version of this agent exists on the server. Reload to continue — your unsaved edits are kept until you do.'**
  String get cardEditorStale;

  /// No description provided for @cardEditorReload.
  ///
  /// In en, this message translates to:
  /// **'Reload'**
  String get cardEditorReload;

  /// No description provided for @libraryRemoveTitle.
  ///
  /// In en, this message translates to:
  /// **'Remove from collection?'**
  String get libraryRemoveTitle;

  /// No description provided for @libraryRemoveBody.
  ///
  /// In en, this message translates to:
  /// **'“{title}” will be removed from your collection. Agents you created stay in the store.'**
  String libraryRemoveBody(Object title);

  /// No description provided for @libraryRemoveConfirm.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get libraryRemoveConfirm;

  /// No description provided for @libraryRemoveSemantic.
  ///
  /// In en, this message translates to:
  /// **'Remove {title} from collection'**
  String libraryRemoveSemantic(Object title);

  /// No description provided for @libraryRemoveFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not remove from collection'**
  String get libraryRemoveFailed;

  /// No description provided for @agentCardFork.
  ///
  /// In en, this message translates to:
  /// **'FORK'**
  String get agentCardFork;

  /// No description provided for @agentDetailStatSaves.
  ///
  /// In en, this message translates to:
  /// **'Saves'**
  String get agentDetailStatSaves;

  /// No description provided for @agentDetailStatRuns.
  ///
  /// In en, this message translates to:
  /// **'Runs'**
  String get agentDetailStatRuns;

  /// No description provided for @agentDetailStatRating.
  ///
  /// In en, this message translates to:
  /// **'Rating'**
  String get agentDetailStatRating;

  /// No description provided for @createEyebrow.
  ///
  /// In en, this message translates to:
  /// **'AUTHOR A NEW AGENT'**
  String get createEyebrow;

  /// No description provided for @createTitle.
  ///
  /// In en, this message translates to:
  /// **'Create Agent'**
  String get createTitle;

  /// No description provided for @createLivePreview.
  ///
  /// In en, this message translates to:
  /// **'LIVE PREVIEW'**
  String get createLivePreview;

  /// No description provided for @createDetected.
  ///
  /// In en, this message translates to:
  /// **'Detected: {label}'**
  String createDetected(Object label);

  /// No description provided for @createForging.
  ///
  /// In en, this message translates to:
  /// **'Forging your agent…'**
  String get createForging;

  /// No description provided for @createSpending.
  ///
  /// In en, this message translates to:
  /// **'Spending 10⚡ · do not close'**
  String get createSpending;

  /// No description provided for @createDone.
  ///
  /// In en, this message translates to:
  /// **'Agent Created!'**
  String get createDone;

  /// No description provided for @createNotEnoughCredits.
  ///
  /// In en, this message translates to:
  /// **'Not enough credits to create. You need 10⚡.'**
  String get createNotEnoughCredits;

  /// No description provided for @createTips.
  ///
  /// In en, this message translates to:
  /// **'Tips for a great prompt'**
  String get createTips;

  /// No description provided for @createLangchainMode.
  ///
  /// In en, this message translates to:
  /// **'LangChain / n8n Mode'**
  String get createLangchainMode;

  /// No description provided for @createLangchainDesc.
  ///
  /// In en, this message translates to:
  /// **'Bind a model, chain type, and tools explicitly.'**
  String get createLangchainDesc;

  /// No description provided for @createPromptStats.
  ///
  /// In en, this message translates to:
  /// **'{chars} chars · {lines} lines'**
  String createPromptStats(Object chars, Object lines);

  /// No description provided for @createNameCounter.
  ///
  /// In en, this message translates to:
  /// **'{count}/80'**
  String createNameCounter(Object count);

  /// No description provided for @createCostCredits.
  ///
  /// In en, this message translates to:
  /// **'10 credits'**
  String get createCostCredits;

  /// No description provided for @createPromptTooShort.
  ///
  /// In en, this message translates to:
  /// **'Write at least {min} characters of prompt to continue.'**
  String createPromptTooShort(int min);

  /// No description provided for @createAgentFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not create the agent. Check your credits and prompt, then try again.'**
  String get createAgentFailed;

  /// No description provided for @createScoreDenominator.
  ///
  /// In en, this message translates to:
  /// **'/100'**
  String get createScoreDenominator;

  /// No description provided for @createStepAnalyze.
  ///
  /// In en, this message translates to:
  /// **'Analyze'**
  String get createStepAnalyze;

  /// No description provided for @createStepProfile.
  ///
  /// In en, this message translates to:
  /// **'Profile'**
  String get createStepProfile;

  /// No description provided for @createStepAvatar.
  ///
  /// In en, this message translates to:
  /// **'Avatar'**
  String get createStepAvatar;

  /// No description provided for @createFineTune.
  ///
  /// In en, this message translates to:
  /// **'Fine-tune'**
  String get createFineTune;

  /// No description provided for @createViewAgent.
  ///
  /// In en, this message translates to:
  /// **'View agent'**
  String get createViewAgent;

  /// No description provided for @createTopUp.
  ///
  /// In en, this message translates to:
  /// **'Top up'**
  String get createTopUp;

  /// No description provided for @createContinue.
  ///
  /// In en, this message translates to:
  /// **'Continue →'**
  String get createContinue;

  /// No description provided for @createUseTemplate.
  ///
  /// In en, this message translates to:
  /// **'Use template'**
  String get createUseTemplate;

  /// No description provided for @createCta.
  ///
  /// In en, this message translates to:
  /// **'Create Agent — 10⚡'**
  String get createCta;

  /// No description provided for @creditsAmount.
  ///
  /// In en, this message translates to:
  /// **'{amount}⚡'**
  String creditsAmount(String amount);

  /// No description provided for @discoverEyebrow.
  ///
  /// In en, this message translates to:
  /// **'DISCOVER'**
  String get discoverEyebrow;

  /// No description provided for @discoverSquadsBlurb.
  ///
  /// In en, this message translates to:
  /// **'Community-made tester personas and squads. Browse, import, or publish your own.'**
  String get discoverSquadsBlurb;

  /// No description provided for @discoverOpenLegend.
  ///
  /// In en, this message translates to:
  /// **'Explore an example workflow'**
  String get discoverOpenLegend;

  /// No description provided for @discoverNewMission.
  ///
  /// In en, this message translates to:
  /// **'Explore an example workflow'**
  String get discoverNewMission;

  /// No description provided for @discoverAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get discoverAll;

  /// No description provided for @discoverSortTrending.
  ///
  /// In en, this message translates to:
  /// **'Trending'**
  String get discoverSortTrending;

  /// No description provided for @discoverSortMostSaved.
  ///
  /// In en, this message translates to:
  /// **'Most saved'**
  String get discoverSortMostSaved;

  /// No description provided for @discoverSortNewest.
  ///
  /// In en, this message translates to:
  /// **'Newest'**
  String get discoverSortNewest;

  /// No description provided for @discoverMySquad.
  ///
  /// In en, this message translates to:
  /// **'My Squad'**
  String get discoverMySquad;

  /// No description provided for @discoverTabAgents.
  ///
  /// In en, this message translates to:
  /// **'Agents'**
  String get discoverTabAgents;

  /// No description provided for @discoverTabWorkflows.
  ///
  /// In en, this message translates to:
  /// **'Shared workflows'**
  String get discoverTabWorkflows;

  /// No description provided for @discoverTabMissions.
  ///
  /// In en, this message translates to:
  /// **'Task templates'**
  String get discoverTabMissions;

  /// No description provided for @discoverTabProvingGrounds.
  ///
  /// In en, this message translates to:
  /// **'Proving Grounds'**
  String get discoverTabProvingGrounds;

  /// No description provided for @discoverAgentsTitle.
  ///
  /// In en, this message translates to:
  /// **'Discover agents that do the work'**
  String get discoverAgentsTitle;

  /// No description provided for @discoverAgentsDesc.
  ///
  /// In en, this message translates to:
  /// **'Reusable AI personas wired to real tools. Save, fork, or run any agent — usage metered on-chain.'**
  String get discoverAgentsDesc;

  /// No description provided for @discoverAgentsUnit.
  ///
  /// In en, this message translates to:
  /// **'agents'**
  String get discoverAgentsUnit;

  /// No description provided for @discoverAgentsSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search agents by name, tool, or archetype…'**
  String get discoverAgentsSearchHint;

  /// No description provided for @discoverWorkflowsTitle.
  ///
  /// In en, this message translates to:
  /// **'Shared Tales'**
  String get discoverWorkflowsTitle;

  /// No description provided for @discoverWorkflowsDesc.
  ///
  /// In en, this message translates to:
  /// **'Published Tales from the community. Open one to see its steps, then import or fork it.'**
  String get discoverWorkflowsDesc;

  /// No description provided for @discoverWorkflowsUnit.
  ///
  /// In en, this message translates to:
  /// **'tales'**
  String get discoverWorkflowsUnit;

  /// No description provided for @discoverWorkflowsSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search shared Tales…'**
  String get discoverWorkflowsSearchHint;

  /// No description provided for @discoverMissionsTitle.
  ///
  /// In en, this message translates to:
  /// **'Mission marketplace'**
  String get discoverMissionsTitle;

  /// No description provided for @discoverMissionsDesc.
  ///
  /// In en, this message translates to:
  /// **'Packaged, runnable automations published by the community. Import and run against your connectors.'**
  String get discoverMissionsDesc;

  /// No description provided for @discoverMissionsUnit.
  ///
  /// In en, this message translates to:
  /// **'missions'**
  String get discoverMissionsUnit;

  /// No description provided for @discoverMissionsSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search published missions…'**
  String get discoverMissionsSearchHint;

  /// No description provided for @discoverProvingTitle.
  ///
  /// In en, this message translates to:
  /// **'Proving Grounds'**
  String get discoverProvingTitle;

  /// No description provided for @discoverProvingUnit.
  ///
  /// In en, this message translates to:
  /// **'squads'**
  String get discoverProvingUnit;

  /// No description provided for @discoverProvingSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search tester squads…'**
  String get discoverProvingSearchHint;

  /// No description provided for @discoverErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'Could not reach the store'**
  String get discoverErrorTitle;

  /// No description provided for @discoverErrorMessage.
  ///
  /// In en, this message translates to:
  /// **'The registry did not respond. Check your connection and try again.'**
  String get discoverErrorMessage;

  /// No description provided for @discoverRetryAction.
  ///
  /// In en, this message translates to:
  /// **'Retry'**
  String get discoverRetryAction;

  /// No description provided for @discoverAgentsEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No agents match your filters'**
  String get discoverAgentsEmptyTitle;

  /// No description provided for @discoverAgentsEmptyMessage.
  ///
  /// In en, this message translates to:
  /// **'Try clearing the archetype or rarity filters.'**
  String get discoverAgentsEmptyMessage;

  /// No description provided for @discoverAgentsEmptyAction.
  ///
  /// In en, this message translates to:
  /// **'Clear filters'**
  String get discoverAgentsEmptyAction;

  /// No description provided for @discoverWorkflowsEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No shared Tales yet'**
  String get discoverWorkflowsEmptyTitle;

  /// No description provided for @discoverWorkflowsEmptyMessage.
  ///
  /// In en, this message translates to:
  /// **'Tales published by the community will appear here.'**
  String get discoverWorkflowsEmptyMessage;

  /// No description provided for @discoverMissionsEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No published missions yet'**
  String get discoverMissionsEmptyTitle;

  /// No description provided for @discoverMissionsEmptyMessage.
  ///
  /// In en, this message translates to:
  /// **'Packaged automations shared by the community will appear here.'**
  String get discoverMissionsEmptyMessage;

  /// No description provided for @discoverProvingEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No tester squads yet'**
  String get discoverProvingEmptyTitle;

  /// No description provided for @discoverProvingEmptyMessage.
  ///
  /// In en, this message translates to:
  /// **'Community-published squads will appear here.'**
  String get discoverProvingEmptyMessage;

  /// No description provided for @discoverTabGuilds.
  ///
  /// In en, this message translates to:
  /// **'Guilds'**
  String get discoverTabGuilds;

  /// No description provided for @discoverGuildsTitle.
  ///
  /// In en, this message translates to:
  /// **'Guilds'**
  String get discoverGuildsTitle;

  /// No description provided for @discoverGuildsDesc.
  ///
  /// In en, this message translates to:
  /// **'Teams that pool agents and people. Open one to see who is in it, then ask to join.'**
  String get discoverGuildsDesc;

  /// No description provided for @discoverGuildsUnit.
  ///
  /// In en, this message translates to:
  /// **'guilds'**
  String get discoverGuildsUnit;

  /// No description provided for @discoverGuildsSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search guilds…'**
  String get discoverGuildsSearchHint;

  /// No description provided for @discoverGuildsEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No guilds yet'**
  String get discoverGuildsEmptyTitle;

  /// No description provided for @discoverGuildsEmptyMessage.
  ///
  /// In en, this message translates to:
  /// **'Guilds founded by the community will appear here.'**
  String get discoverGuildsEmptyMessage;

  /// No description provided for @discoverGuildsAction.
  ///
  /// In en, this message translates to:
  /// **'Found a guild'**
  String get discoverGuildsAction;

  /// No description provided for @discoverProvingPlannedTitle.
  ///
  /// In en, this message translates to:
  /// **'Proving Grounds is on its way'**
  String get discoverProvingPlannedTitle;

  /// No description provided for @discoverProvingPlannedMessage.
  ///
  /// In en, this message translates to:
  /// **'Tester squads shared by the community will be listed here once squads can be published. Until then, run your own squad.'**
  String get discoverProvingPlannedMessage;

  /// No description provided for @paperSheetUses.
  ///
  /// In en, this message translates to:
  /// **'uses'**
  String get paperSheetUses;

  /// No description provided for @paperSheetSaves.
  ///
  /// In en, this message translates to:
  /// **'saves'**
  String get paperSheetSaves;

  /// No description provided for @paperSheetForks.
  ///
  /// In en, this message translates to:
  /// **'forks'**
  String get paperSheetForks;

  /// No description provided for @paperSheetSteps.
  ///
  /// In en, this message translates to:
  /// **'steps'**
  String get paperSheetSteps;

  /// No description provided for @paperSheetMembers.
  ///
  /// In en, this message translates to:
  /// **'members'**
  String get paperSheetMembers;

  /// No description provided for @paperSheetAgents.
  ///
  /// In en, this message translates to:
  /// **'agents'**
  String get paperSheetAgents;

  /// No description provided for @paperSheetPrice.
  ///
  /// In en, this message translates to:
  /// **'Price'**
  String get paperSheetPrice;

  /// No description provided for @paperSheetFree.
  ///
  /// In en, this message translates to:
  /// **'Free'**
  String get paperSheetFree;

  /// No description provided for @paperSheetPerRun.
  ///
  /// In en, this message translates to:
  /// **'{credits} cr / run'**
  String paperSheetPerRun(Object credits);

  /// No description provided for @paperSheetTools.
  ///
  /// In en, this message translates to:
  /// **'Tools'**
  String get paperSheetTools;

  /// No description provided for @paperSheetCreator.
  ///
  /// In en, this message translates to:
  /// **'Creator'**
  String get paperSheetCreator;

  /// No description provided for @paperSheetNoDescription.
  ///
  /// In en, this message translates to:
  /// **'No description yet.'**
  String get paperSheetNoDescription;

  /// No description provided for @paperSheetUse.
  ///
  /// In en, this message translates to:
  /// **'Use'**
  String get paperSheetUse;

  /// No description provided for @paperSheetSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get paperSheetSave;

  /// No description provided for @paperSheetSaved.
  ///
  /// In en, this message translates to:
  /// **'Saved'**
  String get paperSheetSaved;

  /// No description provided for @paperSheetDetails.
  ///
  /// In en, this message translates to:
  /// **'Details'**
  String get paperSheetDetails;

  /// No description provided for @paperSheetOpenTale.
  ///
  /// In en, this message translates to:
  /// **'Open in Tale'**
  String get paperSheetOpenTale;

  /// No description provided for @paperSheetOpenGuild.
  ///
  /// In en, this message translates to:
  /// **'Open guild'**
  String get paperSheetOpenGuild;

  /// No description provided for @paperSheetSigil.
  ///
  /// In en, this message translates to:
  /// **'Sigil of {name}'**
  String paperSheetSigil(Object name);

  /// No description provided for @settingsHintProjectName.
  ///
  /// In en, this message translates to:
  /// **'CI pipeline'**
  String get settingsHintProjectName;

  /// No description provided for @settingsHintOpenapiUrl.
  ///
  /// In en, this message translates to:
  /// **'https://api.example.com/openapi.json'**
  String get settingsHintOpenapiUrl;

  /// No description provided for @settingsHintBaseName.
  ///
  /// In en, this message translates to:
  /// **'Internal Data Warehouse'**
  String get settingsHintBaseName;

  /// No description provided for @settingsHintBaseUrl.
  ///
  /// In en, this message translates to:
  /// **'https://dw.corp.internal:5432'**
  String get settingsHintBaseUrl;

  /// No description provided for @settingsHintHosts.
  ///
  /// In en, this message translates to:
  /// **'dw.corp.internal, metrics.corp.internal'**
  String get settingsHintHosts;

  /// No description provided for @phaseTagPlanned.
  ///
  /// In en, this message translates to:
  /// **'Planned'**
  String get phaseTagPlanned;

  /// No description provided for @phaseTagPlannedHint.
  ///
  /// In en, this message translates to:
  /// **'Shows sample data. Not connected yet.'**
  String get phaseTagPlannedHint;

  /// No description provided for @agentCardMine.
  ///
  /// In en, this message translates to:
  /// **'MINE'**
  String get agentCardMine;

  /// No description provided for @agentCardNoDescription.
  ///
  /// In en, this message translates to:
  /// **'No description yet'**
  String get agentCardNoDescription;

  /// No description provided for @libraryOpen.
  ///
  /// In en, this message translates to:
  /// **'Open'**
  String get libraryOpen;

  /// No description provided for @commonImport.
  ///
  /// In en, this message translates to:
  /// **'Import'**
  String get commonImport;

  /// No description provided for @missionCardEyebrow.
  ///
  /// In en, this message translates to:
  /// **'MISSION · {steps} STEPS'**
  String missionCardEyebrow(Object steps);

  /// No description provided for @workflowCardEyebrow.
  ///
  /// In en, this message translates to:
  /// **'WORKFLOW'**
  String get workflowCardEyebrow;

  /// No description provided for @workflowCardNodes.
  ///
  /// In en, this message translates to:
  /// **'{nodes} nodes'**
  String workflowCardNodes(Object nodes);

  /// Global crash screen (ErrorWidget.builder).
  ///
  /// In en, this message translates to:
  /// **'Something went wrong'**
  String get crashTitle;

  /// Global crash screen (ErrorWidget.builder).
  ///
  /// In en, this message translates to:
  /// **'This screen failed to load. Reloading usually fixes it.'**
  String get crashBody;

  /// Global crash screen (ErrorWidget.builder).
  ///
  /// In en, this message translates to:
  /// **'Technical details'**
  String get crashDetails;

  /// Global crash screen (ErrorWidget.builder).
  ///
  /// In en, this message translates to:
  /// **'Copy diagnostics'**
  String get crashCopy;

  /// Global crash screen (ErrorWidget.builder).
  ///
  /// In en, this message translates to:
  /// **'Reload'**
  String get crashReload;

  /// AgentVisual failed state — image_status == 'failed'.
  ///
  /// In en, this message translates to:
  /// **'Sigil image generation failed'**
  String get agentImageFailed;

  /// AgentVisual failed-state retry affordance.
  ///
  /// In en, this message translates to:
  /// **'Retry sigil generation'**
  String get agentImageRetry;

  /// Warns that regenerating an image is a paid action, so retry is never automatic.
  ///
  /// In en, this message translates to:
  /// **'Retrying costs 3 credits'**
  String get agentImageRetryCostHint;

  /// Title of the in-app Zephyr-style chat assistant panel.
  ///
  /// In en, this message translates to:
  /// **'Dungeon Master'**
  String get assistantTitle;

  /// Semantic label for the topbar button that opens the assistant panel.
  ///
  /// In en, this message translates to:
  /// **'Open Dungeon Master'**
  String get assistantOpenSemantics;

  /// Shown in the assistant panel body when the visitor is signed out.
  ///
  /// In en, this message translates to:
  /// **'Sign in to chat with Dungeon Master.'**
  String get assistantConnectPrompt;

  /// Shown before the first message is sent in a fresh assistant conversation.
  ///
  /// In en, this message translates to:
  /// **'Ask about this page or continue in a project.'**
  String get assistantEmptyState;

  /// Placeholder text for the assistant chat input field.
  ///
  /// In en, this message translates to:
  /// **'Message Dungeon Master…'**
  String get assistantInputHint;

  /// Shown when POST /assistant/chat fails.
  ///
  /// In en, this message translates to:
  /// **'Something went wrong — try again.'**
  String get assistantSendError;

  /// Chip label for one tool call the assistant executed while answering.
  ///
  /// In en, this message translates to:
  /// **'Ran {p0}'**
  String assistantToolRan(Object p0);

  /// Dismissible chip shown while the Discover grid is filtered to one tag (tapped from a card). Tapping it clears the filter.
  ///
  /// In en, this message translates to:
  /// **'Tag: {tag}'**
  String discoverTagFilter(Object tag);

  /// Heading over the fallback set of semantically related cards a search returns when it had no (or not enough) exact matches.
  ///
  /// In en, this message translates to:
  /// **'SIMILAR RESULTS'**
  String get searchSimilarHeading;

  /// Explains the similar-results section when the strict lexical probe found no match at all.
  ///
  /// In en, this message translates to:
  /// **'Nothing matched \"{query}\" exactly. These are the closest cards by meaning.'**
  String searchSimilarNoExactMatch(Object query);

  /// Explains the similar-results section when there were genuine matches but not enough to fill the page.
  ///
  /// In en, this message translates to:
  /// **'Fewer matches than a full page — these are related by meaning, not by an exact match.'**
  String get searchSimilarPartialPage;

  /// Warning banner shown on Store/Discover when OpenSearch has degraded to the SQL fallback path (search.Client.Health reports unhealthy).
  ///
  /// In en, this message translates to:
  /// **'Search is running in a limited mode right now — results may be less relevant than usual.'**
  String get searchDegradedWarning;

  /// No description provided for @loreTitleKicker.
  ///
  /// In en, this message translates to:
  /// **'Knowledge Base'**
  String get loreTitleKicker;

  /// No description provided for @loreTitle.
  ///
  /// In en, this message translates to:
  /// **'Lore'**
  String get loreTitle;

  /// No description provided for @loreSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Give your agents memory: upload documents, capture conversations, map what matters.'**
  String get loreSubtitle;

  /// No description provided for @loreTabDocuments.
  ///
  /// In en, this message translates to:
  /// **'Documents'**
  String get loreTabDocuments;

  /// No description provided for @loreTabMemory.
  ///
  /// In en, this message translates to:
  /// **'Memory'**
  String get loreTabMemory;

  /// No description provided for @loreTabMap.
  ///
  /// In en, this message translates to:
  /// **'Map'**
  String get loreTabMap;

  /// No description provided for @loreNewBase.
  ///
  /// In en, this message translates to:
  /// **'New Lore base'**
  String get loreNewBase;

  /// No description provided for @loreBaseName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get loreBaseName;

  /// No description provided for @loreCreate.
  ///
  /// In en, this message translates to:
  /// **'Create'**
  String get loreCreate;

  /// No description provided for @loreCancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get loreCancel;

  /// No description provided for @loreEmptyBases.
  ///
  /// In en, this message translates to:
  /// **'No Lore bases yet'**
  String get loreEmptyBases;

  /// No description provided for @loreEmptyBasesHint.
  ///
  /// In en, this message translates to:
  /// **'Create one, then add documents your agents can search.'**
  String get loreEmptyBasesHint;

  /// No description provided for @loreEmptyDocs.
  ///
  /// In en, this message translates to:
  /// **'No documents yet'**
  String get loreEmptyDocs;

  /// No description provided for @loreEmptyDocsHint.
  ///
  /// In en, this message translates to:
  /// **'Upload a file or paste text to build this base.'**
  String get loreEmptyDocsHint;

  /// No description provided for @loreUpload.
  ///
  /// In en, this message translates to:
  /// **'Upload file'**
  String get loreUpload;

  /// No description provided for @lorePaste.
  ///
  /// In en, this message translates to:
  /// **'Paste text'**
  String get lorePaste;

  /// No description provided for @lorePasteTitle.
  ///
  /// In en, this message translates to:
  /// **'Title'**
  String get lorePasteTitle;

  /// No description provided for @lorePasteBody.
  ///
  /// In en, this message translates to:
  /// **'Text'**
  String get lorePasteBody;

  /// No description provided for @loreAdd.
  ///
  /// In en, this message translates to:
  /// **'Add'**
  String get loreAdd;

  /// No description provided for @loreSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search this Lore base'**
  String get loreSearchHint;

  /// No description provided for @loreNoResults.
  ///
  /// In en, this message translates to:
  /// **'No matches'**
  String get loreNoResults;

  /// No description provided for @loreDocStatusPending.
  ///
  /// In en, this message translates to:
  /// **'Queued'**
  String get loreDocStatusPending;

  /// No description provided for @loreDocStatusProcessing.
  ///
  /// In en, this message translates to:
  /// **'Processing…'**
  String get loreDocStatusProcessing;

  /// No description provided for @loreDocStatusReady.
  ///
  /// In en, this message translates to:
  /// **'Ready'**
  String get loreDocStatusReady;

  /// No description provided for @loreDocStatusFailed.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t process'**
  String get loreDocStatusFailed;

  /// No description provided for @loreChunkCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 section} other{{count} sections}}'**
  String loreChunkCount(int count);

  /// No description provided for @loreDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get loreDelete;

  /// No description provided for @loreComingSoon.
  ///
  /// In en, this message translates to:
  /// **'Coming soon'**
  String get loreComingSoon;

  /// No description provided for @loreMemoryEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No conversations yet'**
  String get loreMemoryEmptyTitle;

  /// No description provided for @loreMemorySoon.
  ///
  /// In en, this message translates to:
  /// **'An agent\'s memory fills in on its own — once it has a conversation, it appears here. There\'s nothing to create by hand.'**
  String get loreMemorySoon;

  /// No description provided for @loreMemorySessionsTitle.
  ///
  /// In en, this message translates to:
  /// **'CONVERSATIONS'**
  String get loreMemorySessionsTitle;

  /// No description provided for @loreMemoryDistilledTitle.
  ///
  /// In en, this message translates to:
  /// **'DISTILLED INSIGHTS'**
  String get loreMemoryDistilledTitle;

  /// No description provided for @loreMemoryTurns.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 turn} other{{count} turns}}'**
  String loreMemoryTurns(int count);

  /// No description provided for @loreMapSoon.
  ///
  /// In en, this message translates to:
  /// **'An interactive map of the people, places and ideas your agents have learned about.'**
  String get loreMapSoon;

  /// No description provided for @loreMapEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No entities mapped yet'**
  String get loreMapEmptyTitle;

  /// No description provided for @loreMapNoBasesTitle.
  ///
  /// In en, this message translates to:
  /// **'Nothing to map yet'**
  String get loreMapNoBasesTitle;

  /// No description provided for @loreMapDiscoveryHint.
  ///
  /// In en, this message translates to:
  /// **'Turn on Map tracking for a base from the Documents tab.'**
  String get loreMapDiscoveryHint;

  /// No description provided for @loreMapZeroEntitiesHint.
  ///
  /// In en, this message translates to:
  /// **'Entities appear here once your agents\' conversations or documents mention people, places or things worth remembering.'**
  String get loreMapZeroEntitiesHint;

  /// No description provided for @loreEnableGraph.
  ///
  /// In en, this message translates to:
  /// **'Show on Map'**
  String get loreEnableGraph;

  /// No description provided for @loreGraphEnabled.
  ///
  /// In en, this message translates to:
  /// **'On Map'**
  String get loreGraphEnabled;

  /// No description provided for @loreLoadFailedTitle.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t load this'**
  String get loreLoadFailedTitle;

  /// No description provided for @loreLoadFailedMessage.
  ///
  /// In en, this message translates to:
  /// **'Something went wrong loading this. Check your connection and try again.'**
  String get loreLoadFailedMessage;

  /// No description provided for @loreDocFailedGeneric.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t process this file'**
  String get loreDocFailedGeneric;

  /// No description provided for @loreDocFailedDetails.
  ///
  /// In en, this message translates to:
  /// **'Details: {error}'**
  String loreDocFailedDetails(Object error);

  /// No description provided for @loreUploadFailed.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t upload — check the file and try again.'**
  String get loreUploadFailed;

  /// No description provided for @loreActionFailed.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t complete that. Try again.'**
  String get loreActionFailed;

  /// No description provided for @loreDocProcessingElapsed.
  ///
  /// In en, this message translates to:
  /// **'Processing for {minutes}m'**
  String loreDocProcessingElapsed(int minutes);

  /// No description provided for @loreFileIssueEmptyFilename.
  ///
  /// In en, this message translates to:
  /// **'This file has no name.'**
  String get loreFileIssueEmptyFilename;

  /// No description provided for @loreFileIssueUnsupportedType.
  ///
  /// In en, this message translates to:
  /// **'Unsupported file type ({ext}).'**
  String loreFileIssueUnsupportedType(Object ext);

  /// No description provided for @loreFileIssueEmptyFile.
  ///
  /// In en, this message translates to:
  /// **'This file is empty.'**
  String get loreFileIssueEmptyFile;

  /// No description provided for @loreFileIssueTooLarge.
  ///
  /// In en, this message translates to:
  /// **'This file is {sizeMb} MB — the limit is {limitMb} MB.'**
  String loreFileIssueTooLarge(Object sizeMb, Object limitMb);

  /// No description provided for @loreLayerFact.
  ///
  /// In en, this message translates to:
  /// **'Fact'**
  String get loreLayerFact;

  /// No description provided for @loreLayerScenario.
  ///
  /// In en, this message translates to:
  /// **'Scenario'**
  String get loreLayerScenario;

  /// No description provided for @loreLayerCore.
  ///
  /// In en, this message translates to:
  /// **'Core'**
  String get loreLayerCore;

  /// No description provided for @loreLayerNote.
  ///
  /// In en, this message translates to:
  /// **'Note'**
  String get loreLayerNote;

  /// No description provided for @aiProviderAnthropic.
  ///
  /// In en, this message translates to:
  /// **'Anthropic'**
  String get aiProviderAnthropic;

  /// No description provided for @aiProviderGemini.
  ///
  /// In en, this message translates to:
  /// **'Gemini'**
  String get aiProviderGemini;

  /// No description provided for @aiProviderOpenAiCompat.
  ///
  /// In en, this message translates to:
  /// **'OpenAI-compatible'**
  String get aiProviderOpenAiCompat;

  /// No description provided for @settingsMyAiTab.
  ///
  /// In en, this message translates to:
  /// **'My AI Provider'**
  String get settingsMyAiTab;

  /// No description provided for @settingsMyAiEyebrow.
  ///
  /// In en, this message translates to:
  /// **'BRING YOUR OWN KEY'**
  String get settingsMyAiEyebrow;

  /// No description provided for @settingsMyAiBlurb.
  ///
  /// In en, this message translates to:
  /// **'Run your agent chats on your own Anthropic, Gemini or OpenAI-compatible key. The key is stored encrypted and is only ever shown masked.'**
  String get settingsMyAiBlurb;

  /// No description provided for @settingsMyAiConnectWallet.
  ///
  /// In en, this message translates to:
  /// **'Sign in to use your own AI provider.'**
  String get settingsMyAiConnectWallet;

  /// No description provided for @settingsMyAiLoading.
  ///
  /// In en, this message translates to:
  /// **'Loading your AI provider…'**
  String get settingsMyAiLoading;

  /// No description provided for @settingsMyAiLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t load your AI provider.'**
  String get settingsMyAiLoadFailed;

  /// No description provided for @settingsMyAiRetry.
  ///
  /// In en, this message translates to:
  /// **'Retry'**
  String get settingsMyAiRetry;

  /// No description provided for @settingsMyAiStatusActive.
  ///
  /// In en, this message translates to:
  /// **'Active — your agent chats run on your {provider} key.'**
  String settingsMyAiStatusActive(Object provider);

  /// No description provided for @settingsMyAiStatusPaused.
  ///
  /// In en, this message translates to:
  /// **'Saved but switched off — agent chats use the platform model.'**
  String get settingsMyAiStatusPaused;

  /// No description provided for @settingsMyAiStatusNone.
  ///
  /// In en, this message translates to:
  /// **'Not set — agent chats use the platform model.'**
  String get settingsMyAiStatusNone;

  /// No description provided for @settingsMyAiProvider.
  ///
  /// In en, this message translates to:
  /// **'Provider'**
  String get settingsMyAiProvider;

  /// No description provided for @settingsMyAiProviderPlatform.
  ///
  /// In en, this message translates to:
  /// **'Platform default'**
  String get settingsMyAiProviderPlatform;

  /// No description provided for @settingsMyAiBaseUrl.
  ///
  /// In en, this message translates to:
  /// **'Base URL'**
  String get settingsMyAiBaseUrl;

  /// No description provided for @settingsMyAiBaseUrlFixed.
  ///
  /// In en, this message translates to:
  /// **'Fixed for this provider.'**
  String get settingsMyAiBaseUrlFixed;

  /// No description provided for @settingsMyAiBaseUrlCompat.
  ///
  /// In en, this message translates to:
  /// **'The OpenAI-compatible endpoint that serves /chat/completions.'**
  String get settingsMyAiBaseUrlCompat;

  /// No description provided for @settingsMyAiBaseUrlRequired.
  ///
  /// In en, this message translates to:
  /// **'A base URL is required for this provider.'**
  String get settingsMyAiBaseUrlRequired;

  /// No description provided for @settingsMyAiApiKey.
  ///
  /// In en, this message translates to:
  /// **'API key'**
  String get settingsMyAiApiKey;

  /// No description provided for @settingsMyAiApiKeyKeep.
  ///
  /// In en, this message translates to:
  /// **'Key set · {masked} — leave blank to keep it.'**
  String settingsMyAiApiKeyKeep(Object masked);

  /// No description provided for @settingsMyAiApiKeyEnter.
  ///
  /// In en, this message translates to:
  /// **'Paste your {provider} API key.'**
  String settingsMyAiApiKeyEnter(Object provider);

  /// No description provided for @settingsMyAiApiKeyRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter an API key.'**
  String get settingsMyAiApiKeyRequired;

  /// No description provided for @settingsMyAiModel.
  ///
  /// In en, this message translates to:
  /// **'Model'**
  String get settingsMyAiModel;

  /// No description provided for @settingsMyAiModelHelp.
  ///
  /// In en, this message translates to:
  /// **'Pick a suggestion or type any model id. You can change it per chat too.'**
  String get settingsMyAiModelHelp;

  /// No description provided for @settingsMyAiEnabled.
  ///
  /// In en, this message translates to:
  /// **'Use for my agent chats'**
  String get settingsMyAiEnabled;

  /// No description provided for @settingsMyAiTest.
  ///
  /// In en, this message translates to:
  /// **'Test'**
  String get settingsMyAiTest;

  /// No description provided for @settingsMyAiTestOk.
  ///
  /// In en, this message translates to:
  /// **'Connected · {ms} ms'**
  String settingsMyAiTestOk(int ms);

  /// No description provided for @settingsMyAiTestFailed.
  ///
  /// In en, this message translates to:
  /// **'Connection failed.'**
  String get settingsMyAiTestFailed;

  /// No description provided for @settingsMyAiSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get settingsMyAiSave;

  /// No description provided for @settingsMyAiSaved.
  ///
  /// In en, this message translates to:
  /// **'Your AI provider is saved'**
  String get settingsMyAiSaved;

  /// No description provided for @settingsMyAiSaveFailed.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t save your AI provider.'**
  String get settingsMyAiSaveFailed;

  /// No description provided for @settingsMyAiRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get settingsMyAiRemove;

  /// No description provided for @settingsMyAiRemoveTitle.
  ///
  /// In en, this message translates to:
  /// **'Remove your AI provider?'**
  String get settingsMyAiRemoveTitle;

  /// No description provided for @settingsMyAiRemoveBody.
  ///
  /// In en, this message translates to:
  /// **'Your stored key is deleted and agent chats go back to the platform model.'**
  String get settingsMyAiRemoveBody;

  /// No description provided for @settingsMyAiRemoved.
  ///
  /// In en, this message translates to:
  /// **'Your AI provider was removed'**
  String get settingsMyAiRemoved;

  /// No description provided for @settingsMyAiRemoveFailed.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t remove your AI provider.'**
  String get settingsMyAiRemoveFailed;

  /// No description provided for @agentChatSourceUser.
  ///
  /// In en, this message translates to:
  /// **'Running on your {provider} key'**
  String agentChatSourceUser(Object provider);

  /// No description provided for @agentChatSourceUserModel.
  ///
  /// In en, this message translates to:
  /// **'Running on your {provider} key · {model}'**
  String agentChatSourceUserModel(Object provider, Object model);

  /// No description provided for @agentChatSourcePlatform.
  ///
  /// In en, this message translates to:
  /// **'Platform model'**
  String get agentChatSourcePlatform;

  /// No description provided for @agentChatSourcePlatformModel.
  ///
  /// In en, this message translates to:
  /// **'Platform model · {model}'**
  String agentChatSourcePlatformModel(Object model);

  /// No description provided for @agentChatModelChip.
  ///
  /// In en, this message translates to:
  /// **'Model: {model}'**
  String agentChatModelChip(Object model);

  /// No description provided for @agentChatModelDefault.
  ///
  /// In en, this message translates to:
  /// **'Default model'**
  String get agentChatModelDefault;

  /// No description provided for @agentChatModelTitle.
  ///
  /// In en, this message translates to:
  /// **'Model for this chat'**
  String get agentChatModelTitle;

  /// No description provided for @agentChatModelBody.
  ///
  /// In en, this message translates to:
  /// **'Sent with each message in this chat. Runs on your own provider key.'**
  String get agentChatModelBody;

  /// No description provided for @agentChatModelApply.
  ///
  /// In en, this message translates to:
  /// **'Apply'**
  String get agentChatModelApply;

  /// No description provided for @loreTabSkills.
  ///
  /// In en, this message translates to:
  /// **'Skills'**
  String get loreTabSkills;

  /// No description provided for @loreTabCodeGraph.
  ///
  /// In en, this message translates to:
  /// **'CodeGraph'**
  String get loreTabCodeGraph;

  /// No description provided for @loreTabApprovals.
  ///
  /// In en, this message translates to:
  /// **'Approvals'**
  String get loreTabApprovals;

  /// No description provided for @loreApprovalsEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No approvals pending'**
  String get loreApprovalsEmptyTitle;

  /// No description provided for @loreApprovalsEmptyHint.
  ///
  /// In en, this message translates to:
  /// **'New memory candidate entries requiring review will appear here.'**
  String get loreApprovalsEmptyHint;

  /// No description provided for @loreApprove.
  ///
  /// In en, this message translates to:
  /// **'Approve'**
  String get loreApprove;

  /// No description provided for @loreReject.
  ///
  /// In en, this message translates to:
  /// **'Reject'**
  String get loreReject;

  /// No description provided for @loreSkillsEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No skills defined'**
  String get loreSkillsEmptyTitle;

  /// No description provided for @loreSkillsEmptyHint.
  ///
  /// In en, this message translates to:
  /// **'Skills allow agents to reuse proven workflows and tool sequences.'**
  String get loreSkillsEmptyHint;

  /// No description provided for @loreNewSkill.
  ///
  /// In en, this message translates to:
  /// **'New Skill'**
  String get loreNewSkill;

  /// No description provided for @loreCodeEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No code symbols parsed'**
  String get loreCodeEmptyTitle;

  /// No description provided for @loreCodeEmptyHint.
  ///
  /// In en, this message translates to:
  /// **'Ingest a code repository to map functions, types, and calls into memory.'**
  String get loreCodeEmptyHint;

  /// No description provided for @agentDetailLoreSection.
  ///
  /// In en, this message translates to:
  /// **'MEMORY & KNOWLEDGE (LORE)'**
  String get agentDetailLoreSection;

  /// No description provided for @agentDetailLoreBadge.
  ///
  /// In en, this message translates to:
  /// **'LORE'**
  String get agentDetailLoreBadge;

  /// No description provided for @agentDetailLoreAdd.
  ///
  /// In en, this message translates to:
  /// **'Bind Memory / Lore'**
  String get agentDetailLoreAdd;

  /// No description provided for @agentDetailLoreManage.
  ///
  /// In en, this message translates to:
  /// **'Manage bindings'**
  String get agentDetailLoreManage;

  /// No description provided for @agentDetailLoreDone.
  ///
  /// In en, this message translates to:
  /// **'Done'**
  String get agentDetailLoreDone;

  /// No description provided for @agentDetailLoreLoading.
  ///
  /// In en, this message translates to:
  /// **'Loading bindings…'**
  String get agentDetailLoreLoading;

  /// No description provided for @agentDetailLoreNone.
  ///
  /// In en, this message translates to:
  /// **'No Memory Hub or Lore bound yet.'**
  String get agentDetailLoreNone;

  /// No description provided for @agentDetailLoreLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t load Lore bindings.'**
  String get agentDetailLoreLoadFailed;

  /// No description provided for @agentDetailLoreRetry.
  ///
  /// In en, this message translates to:
  /// **'Retry'**
  String get agentDetailLoreRetry;

  /// No description provided for @agentDetailLoreModeAuto.
  ///
  /// In en, this message translates to:
  /// **'Auto (Direct)'**
  String get agentDetailLoreModeAuto;

  /// No description provided for @agentDetailLoreModeTool.
  ///
  /// In en, this message translates to:
  /// **'Tool (On-demand)'**
  String get agentDetailLoreModeTool;

  /// No description provided for @agentDetailLoreModeReadOnly.
  ///
  /// In en, this message translates to:
  /// **'Read Only'**
  String get agentDetailLoreModeReadOnly;

  /// No description provided for @agentDetailLoreModeAppendOnly.
  ///
  /// In en, this message translates to:
  /// **'Append Only'**
  String get agentDetailLoreModeAppendOnly;

  /// No description provided for @agentDetailLoreModeReadWrite.
  ///
  /// In en, this message translates to:
  /// **'Read & Write'**
  String get agentDetailLoreModeReadWrite;

  /// No description provided for @agentDetailLoreModeIsolated.
  ///
  /// In en, this message translates to:
  /// **'Isolated'**
  String get agentDetailLoreModeIsolated;

  /// No description provided for @taleEyebrow.
  ///
  /// In en, this message translates to:
  /// **'YOUR TALES'**
  String get taleEyebrow;

  /// No description provided for @taleTitle.
  ///
  /// In en, this message translates to:
  /// **'Tale'**
  String get taleTitle;

  /// No description provided for @taleSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Build agent workflows, save them as Tales and run them any time.'**
  String get taleSubtitle;

  /// No description provided for @taleNew.
  ///
  /// In en, this message translates to:
  /// **'New Tale'**
  String get taleNew;

  /// No description provided for @taleTabTales.
  ///
  /// In en, this message translates to:
  /// **'Tales'**
  String get taleTabTales;

  /// No description provided for @taleTabRuns.
  ///
  /// In en, this message translates to:
  /// **'Runs'**
  String get taleTabRuns;

  /// No description provided for @taleSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search Tales'**
  String get taleSearchHint;

  /// No description provided for @taleEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No Tales yet'**
  String get taleEmptyTitle;

  /// No description provided for @taleEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'See how a saved workflow runs with a ready-to-use example.'**
  String get taleEmptyBody;

  /// No description provided for @taleNoMatchTitle.
  ///
  /// In en, this message translates to:
  /// **'No Tales match your search'**
  String get taleNoMatchTitle;

  /// No description provided for @taleNoMatchBody.
  ///
  /// In en, this message translates to:
  /// **'Try a different name or clear the search.'**
  String get taleNoMatchBody;

  /// No description provided for @taleErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t load your Tales'**
  String get taleErrorTitle;

  /// No description provided for @taleErrorBody.
  ///
  /// In en, this message translates to:
  /// **'Check your connection and try again.'**
  String get taleErrorBody;

  /// No description provided for @taleRunsEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No runs yet'**
  String get taleRunsEmptyTitle;

  /// No description provided for @taleRunsEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'Run a Tale and its executions will show up here.'**
  String get taleRunsEmptyBody;

  /// No description provided for @taleOpen.
  ///
  /// In en, this message translates to:
  /// **'Open'**
  String get taleOpen;

  /// No description provided for @taleRun.
  ///
  /// In en, this message translates to:
  /// **'Run'**
  String get taleRun;

  /// No description provided for @talePublish.
  ///
  /// In en, this message translates to:
  /// **'Publish'**
  String get talePublish;

  /// No description provided for @taleUnpublish.
  ///
  /// In en, this message translates to:
  /// **'Unpublish'**
  String get taleUnpublish;

  /// No description provided for @taleDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get taleDelete;

  /// No description provided for @taleDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete this Tale?'**
  String get taleDeleteTitle;

  /// No description provided for @taleDeleteBody.
  ///
  /// In en, this message translates to:
  /// **'This permanently removes the Tale and its saved versions.'**
  String get taleDeleteBody;

  /// No description provided for @taleDeleteFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not delete the Tale.'**
  String get taleDeleteFailed;

  /// No description provided for @taleRunFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not start the run.'**
  String get taleRunFailed;

  /// No description provided for @taleNodeCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 step} other{{count} steps}}'**
  String taleNodeCount(int count);

  /// No description provided for @taleLastRun.
  ///
  /// In en, this message translates to:
  /// **'Last run: {status}'**
  String taleLastRun(String status);

  /// No description provided for @taleNeverRun.
  ///
  /// In en, this message translates to:
  /// **'Never run'**
  String get taleNeverRun;

  /// No description provided for @taleDraftName.
  ///
  /// In en, this message translates to:
  /// **'Untitled Tale'**
  String get taleDraftName;

  /// No description provided for @taleNotFoundTitle.
  ///
  /// In en, this message translates to:
  /// **'Tale not found'**
  String get taleNotFoundTitle;

  /// No description provided for @taleNotFoundBody.
  ///
  /// In en, this message translates to:
  /// **'It may have been deleted, or you may not have access to it.'**
  String get taleNotFoundBody;

  /// No description provided for @taleBackToTales.
  ///
  /// In en, this message translates to:
  /// **'Back to Tales'**
  String get taleBackToTales;

  /// No description provided for @taleClose.
  ///
  /// In en, this message translates to:
  /// **'Close'**
  String get taleClose;

  /// No description provided for @taleNameHint.
  ///
  /// In en, this message translates to:
  /// **'Tale name'**
  String get taleNameHint;

  /// No description provided for @taleDiscardTitle.
  ///
  /// In en, this message translates to:
  /// **'Discard changes?'**
  String get taleDiscardTitle;

  /// No description provided for @taleDiscard.
  ///
  /// In en, this message translates to:
  /// **'Discard'**
  String get taleDiscard;

  /// No description provided for @taleRenameTitle.
  ///
  /// In en, this message translates to:
  /// **'Rename Tale'**
  String get taleRenameTitle;

  /// No description provided for @profileEyebrow.
  ///
  /// In en, this message translates to:
  /// **'CREATOR'**
  String get profileEyebrow;

  /// No description provided for @engineIntro.
  ///
  /// In en, this message translates to:
  /// **'The same agent — {agent} — rendered three ways. The card frame, title, archetype tag, rarity badge, saves and creator stay identical; only the image region’s art style changes.'**
  String engineIntro(Object agent);

  /// No description provided for @engineEnginesLabel.
  ///
  /// In en, this message translates to:
  /// **'Render engines'**
  String get engineEnginesLabel;

  /// No description provided for @agentDetailStateEyebrow.
  ///
  /// In en, this message translates to:
  /// **'AGENT'**
  String get agentDetailStateEyebrow;

  /// No description provided for @agentDetailEyebrow.
  ///
  /// In en, this message translates to:
  /// **'{archetype} · {rarity}'**
  String agentDetailEyebrow(Object archetype, Object rarity);

  /// No description provided for @agentDetailSectionCapabilities.
  ///
  /// In en, this message translates to:
  /// **'Capabilities'**
  String get agentDetailSectionCapabilities;

  /// No description provided for @agentDetailSectionTools.
  ///
  /// In en, this message translates to:
  /// **'Tools'**
  String get agentDetailSectionTools;

  /// No description provided for @agentDetailSectionPrompt.
  ///
  /// In en, this message translates to:
  /// **'System prompt'**
  String get agentDetailSectionPrompt;

  /// No description provided for @agentDetailSectionReviews.
  ///
  /// In en, this message translates to:
  /// **'Reviews'**
  String get agentDetailSectionReviews;

  /// No description provided for @agentDetailSectionSimilar.
  ///
  /// In en, this message translates to:
  /// **'Similar agents'**
  String get agentDetailSectionSimilar;

  /// No description provided for @agentChatEyebrow.
  ///
  /// In en, this message translates to:
  /// **'AGENT CHAT'**
  String get agentChatEyebrow;

  /// No description provided for @agentChatOnlineStatus.
  ///
  /// In en, this message translates to:
  /// **'{archetype} · Online'**
  String agentChatOnlineStatus(Object archetype);

  /// No description provided for @createSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Describe what your agent should do. We analyze the prompt, assign an archetype and rarity, and generate a unique Sigil.'**
  String get createSubtitle;

  /// No description provided for @createPreviewFootnote.
  ///
  /// In en, this message translates to:
  /// **'Archetype is detected from your prompt. Rarity, Sigil and the final card are minted when you create.'**
  String get createPreviewFootnote;

  /// No description provided for @createStepAnalyzeNote.
  ///
  /// In en, this message translates to:
  /// **'prompt intent'**
  String get createStepAnalyzeNote;

  /// No description provided for @createStepProfileNote.
  ///
  /// In en, this message translates to:
  /// **'archetype & rarity'**
  String get createStepProfileNote;

  /// No description provided for @createStepAvatarNote.
  ///
  /// In en, this message translates to:
  /// **'Sigil emblem'**
  String get createStepAvatarNote;

  /// No description provided for @createStepSaveNote.
  ///
  /// In en, this message translates to:
  /// **'on-chain record'**
  String get createStepSaveNote;

  /// No description provided for @createStepBasicInfo.
  ///
  /// In en, this message translates to:
  /// **'Basic Info'**
  String get createStepBasicInfo;

  /// No description provided for @createStepPrompt.
  ///
  /// In en, this message translates to:
  /// **'Prompt'**
  String get createStepPrompt;

  /// No description provided for @createStepReview.
  ///
  /// In en, this message translates to:
  /// **'Review'**
  String get createStepReview;

  /// No description provided for @createFieldTitle.
  ///
  /// In en, this message translates to:
  /// **'Title'**
  String get createFieldTitle;

  /// No description provided for @createTitleHint.
  ///
  /// In en, this message translates to:
  /// **'Migration Mage'**
  String get createTitleHint;

  /// No description provided for @createFieldDescription.
  ///
  /// In en, this message translates to:
  /// **'Description'**
  String get createFieldDescription;

  /// No description provided for @createFieldDescriptionNote.
  ///
  /// In en, this message translates to:
  /// **' · optional but encouraged'**
  String get createFieldDescriptionNote;

  /// No description provided for @createDescHint.
  ///
  /// In en, this message translates to:
  /// **'A one-line summary buyers will see on the card.'**
  String get createDescHint;

  /// No description provided for @createFieldCategory.
  ///
  /// In en, this message translates to:
  /// **'Category'**
  String get createFieldCategory;

  /// No description provided for @createFieldSystemPrompt.
  ///
  /// In en, this message translates to:
  /// **'System prompt'**
  String get createFieldSystemPrompt;

  /// No description provided for @createPromptHint.
  ///
  /// In en, this message translates to:
  /// **'You are an expert that…'**
  String get createPromptHint;

  /// No description provided for @createTipsBody.
  ///
  /// In en, this message translates to:
  /// **'• State the role and the single outcome it owns.\n• List the tools it may call and any guardrails.\n• Give one concrete example of input → action.'**
  String get createTipsBody;

  /// No description provided for @createFieldLlmModel.
  ///
  /// In en, this message translates to:
  /// **'LLM model'**
  String get createFieldLlmModel;

  /// No description provided for @createFieldChainType.
  ///
  /// In en, this message translates to:
  /// **'Chain type'**
  String get createFieldChainType;

  /// No description provided for @createFieldTools.
  ///
  /// In en, this message translates to:
  /// **'Tools'**
  String get createFieldTools;

  /// No description provided for @createFieldSummary.
  ///
  /// In en, this message translates to:
  /// **'Summary'**
  String get createFieldSummary;

  /// No description provided for @createFieldQualityScore.
  ///
  /// In en, this message translates to:
  /// **'Quality score'**
  String get createFieldQualityScore;

  /// No description provided for @createBoostIt.
  ///
  /// In en, this message translates to:
  /// **'Boost it: {suggestion}'**
  String createBoostIt(Object suggestion);

  /// No description provided for @createBalanceAfter.
  ///
  /// In en, this message translates to:
  /// **'Balance after:'**
  String get createBalanceAfter;

  /// No description provided for @guildDetailEyebrow.
  ///
  /// In en, this message translates to:
  /// **'GUILD'**
  String get guildDetailEyebrow;

  /// No description provided for @guildCreateEyebrow.
  ///
  /// In en, this message translates to:
  /// **'NEW GUILD'**
  String get guildCreateEyebrow;

  /// No description provided for @guildCreateSectionIdentity.
  ///
  /// In en, this message translates to:
  /// **'Identity'**
  String get guildCreateSectionIdentity;

  /// No description provided for @guildCreateSectionCapacity.
  ///
  /// In en, this message translates to:
  /// **'Capacity'**
  String get guildCreateSectionCapacity;

  /// No description provided for @guildCreateSectionVisibility.
  ///
  /// In en, this message translates to:
  /// **'Visibility'**
  String get guildCreateSectionVisibility;

  /// No description provided for @dungeonMasterSend.
  ///
  /// In en, this message translates to:
  /// **'Send message'**
  String get dungeonMasterSend;

  /// No description provided for @squadSectionPersonas.
  ///
  /// In en, this message translates to:
  /// **'Personas'**
  String get squadSectionPersonas;

  /// No description provided for @squadSectionSecurity.
  ///
  /// In en, this message translates to:
  /// **'Security'**
  String get squadSectionSecurity;

  /// No description provided for @squadSecurityNote.
  ///
  /// In en, this message translates to:
  /// **'The adversary persona attacks your guardrails with injections, jailbreaks and SSRF-style URLs. Any finding it reports is a security issue, not a UX one.'**
  String get squadSecurityNote;

  /// No description provided for @squadSectionScorecard.
  ///
  /// In en, this message translates to:
  /// **'Scorecard'**
  String get squadSectionScorecard;

  /// No description provided for @obsTitle.
  ///
  /// In en, this message translates to:
  /// **'Execution'**
  String get obsTitle;

  /// No description provided for @obsSummary.
  ///
  /// In en, this message translates to:
  /// **'Summary'**
  String get obsSummary;

  /// No description provided for @obsStatDuration.
  ///
  /// In en, this message translates to:
  /// **'Duration'**
  String get obsStatDuration;

  /// No description provided for @obsStatCredits.
  ///
  /// In en, this message translates to:
  /// **'Credits spent'**
  String get obsStatCredits;

  /// No description provided for @obsStatSteps.
  ///
  /// In en, this message translates to:
  /// **'Steps done'**
  String get obsStatSteps;

  /// No description provided for @obsStepFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get obsStepFailed;

  /// No description provided for @obsStepDone.
  ///
  /// In en, this message translates to:
  /// **'Done'**
  String get obsStepDone;

  /// No description provided for @obsStepAwaiting.
  ///
  /// In en, this message translates to:
  /// **'Awaiting'**
  String get obsStepAwaiting;

  /// No description provided for @obsStatusAwaiting.
  ///
  /// In en, this message translates to:
  /// **'Awaiting approval'**
  String get obsStatusAwaiting;

  /// No description provided for @obsPausedForApproval.
  ///
  /// In en, this message translates to:
  /// **'Paused for approval'**
  String get obsPausedForApproval;

  /// No description provided for @obsPausedLog.
  ///
  /// In en, this message translates to:
  /// **'Paused for human approval before continuing.'**
  String get obsPausedLog;

  /// No description provided for @obsStatusCompleted.
  ///
  /// In en, this message translates to:
  /// **'Completed'**
  String get obsStatusCompleted;

  /// No description provided for @obsStatusFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get obsStatusFailed;

  /// No description provided for @obsStatusRunning.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get obsStatusRunning;

  /// No description provided for @obsStartedJustNow.
  ///
  /// In en, this message translates to:
  /// **'started just now'**
  String get obsStartedJustNow;

  /// No description provided for @obsStartedMinutesAgo.
  ///
  /// In en, this message translates to:
  /// **'started {count}m ago'**
  String obsStartedMinutesAgo(int count);

  /// No description provided for @obsStartedHoursAgo.
  ///
  /// In en, this message translates to:
  /// **'started {count}h ago'**
  String obsStartedHoursAgo(int count);

  /// No description provided for @obsStartedDaysAgo.
  ///
  /// In en, this message translates to:
  /// **'started {count}d ago'**
  String obsStartedDaysAgo(int count);

  /// No description provided for @obsApprove.
  ///
  /// In en, this message translates to:
  /// **'Approve & continue'**
  String get obsApprove;

  /// No description provided for @loreCandidateLabel.
  ///
  /// In en, this message translates to:
  /// **'Candidate · {layer}'**
  String loreCandidateLabel(String layer);

  /// No description provided for @loreChunkEdited.
  ///
  /// In en, this message translates to:
  /// **'Edited'**
  String get loreChunkEdited;

  /// No description provided for @loreChunkSuperseded.
  ///
  /// In en, this message translates to:
  /// **'Superseded'**
  String get loreChunkSuperseded;

  /// No description provided for @loreLayerField.
  ///
  /// In en, this message translates to:
  /// **'Layer'**
  String get loreLayerField;

  /// No description provided for @loreSkillDescription.
  ///
  /// In en, this message translates to:
  /// **'Description'**
  String get loreSkillDescription;

  /// No description provided for @loreSkillMarkdown.
  ///
  /// In en, this message translates to:
  /// **'SKILL.md Markdown'**
  String get loreSkillMarkdown;

  /// No description provided for @loreSkillView.
  ///
  /// In en, this message translates to:
  /// **'View SKILL.md'**
  String get loreSkillView;

  /// No description provided for @loreSkillAwaitingReview.
  ///
  /// In en, this message translates to:
  /// **'Awaiting review'**
  String get loreSkillAwaitingReview;

  /// No description provided for @loreKindAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get loreKindAll;

  /// No description provided for @loreSymbolRefs.
  ///
  /// In en, this message translates to:
  /// **'{count} refs'**
  String loreSymbolRefs(int count);

  /// No description provided for @mcpBasesEyebrow.
  ///
  /// In en, this message translates to:
  /// **'EMBASSY · MCP BASES'**
  String get mcpBasesEyebrow;

  /// No description provided for @mcpBasesNotesSection.
  ///
  /// In en, this message translates to:
  /// **'Notes'**
  String get mcpBasesNotesSection;

  /// No description provided for @toolsetEyebrow.
  ///
  /// In en, this message translates to:
  /// **'EMBASSY · TOOLSET'**
  String get toolsetEyebrow;

  /// No description provided for @toolsetManageSection.
  ///
  /// In en, this message translates to:
  /// **'Manage'**
  String get toolsetManageSection;

  /// No description provided for @reflexFilterAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get reflexFilterAll;

  /// No description provided for @reflexFilterWebhook.
  ///
  /// In en, this message translates to:
  /// **'Webhook'**
  String get reflexFilterWebhook;

  /// No description provided for @reflexFilterSchedule.
  ///
  /// In en, this message translates to:
  /// **'Schedule'**
  String get reflexFilterSchedule;

  /// No description provided for @reflexFilterEvent.
  ///
  /// In en, this message translates to:
  /// **'Event'**
  String get reflexFilterEvent;

  /// No description provided for @reflexFilterOnChain.
  ///
  /// In en, this message translates to:
  /// **'On-chain'**
  String get reflexFilterOnChain;

  /// No description provided for @legendVersionRow.
  ///
  /// In en, this message translates to:
  /// **'v{version} · {name}'**
  String legendVersionRow(String version, String name);

  /// No description provided for @legendDiffRenamed.
  ///
  /// In en, this message translates to:
  /// **'Renamed: \"{from}\" → \"{to}\"'**
  String legendDiffRenamed(String from, String to);

  /// No description provided for @legendNoVersionHistory.
  ///
  /// In en, this message translates to:
  /// **'No version history yet — save a few times.'**
  String get legendNoVersionHistory;

  /// No description provided for @legendAgoMinutes.
  ///
  /// In en, this message translates to:
  /// **'{count}m ago'**
  String legendAgoMinutes(int count);

  /// No description provided for @legendAgoHours.
  ///
  /// In en, this message translates to:
  /// **'{count}h ago'**
  String legendAgoHours(int count);

  /// No description provided for @legendAgoDays.
  ///
  /// In en, this message translates to:
  /// **'{count}d ago'**
  String legendAgoDays(int count);

  /// No description provided for @legendImportIntro.
  ///
  /// In en, this message translates to:
  /// **'Bring a workflow over from another builder. We map supported nodes to Legend equivalents and flag anything we can\'t translate.'**
  String get legendImportIntro;

  /// No description provided for @legendConnectedSnack.
  ///
  /// In en, this message translates to:
  /// **'Connected · {from} → {to}'**
  String legendConnectedSnack(String from, String to);

  /// No description provided for @legendEdgeSplitSnack.
  ///
  /// In en, this message translates to:
  /// **'Connection split — condition node added'**
  String get legendEdgeSplitSnack;

  /// No description provided for @legendImportedSnack.
  ///
  /// In en, this message translates to:
  /// **'Imported \"{name}\" to your workflows'**
  String legendImportedSnack(String name);

  /// No description provided for @settingsTabAppearance.
  ///
  /// In en, this message translates to:
  /// **'Appearance'**
  String get settingsTabAppearance;

  /// No description provided for @settingsTabNotifications.
  ///
  /// In en, this message translates to:
  /// **'Notifications'**
  String get settingsTabNotifications;

  /// No description provided for @settingsTabDeveloper.
  ///
  /// In en, this message translates to:
  /// **'Developer'**
  String get settingsTabDeveloper;

  /// No description provided for @settingsDevTabMcp.
  ///
  /// In en, this message translates to:
  /// **'MCP Bridge'**
  String get settingsDevTabMcp;

  /// No description provided for @settingsToolsetsEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No toolsets yet'**
  String get settingsToolsetsEmptyTitle;

  /// No description provided for @settingsToolsetsEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'Import an OpenAPI spec or an MCP server above and it will show up here.'**
  String get settingsToolsetsEmptyBody;

  /// No description provided for @settingsDevTabOrchestration.
  ///
  /// In en, this message translates to:
  /// **'Orchestration'**
  String get settingsDevTabOrchestration;

  /// No description provided for @settingsDevTabConnectors.
  ///
  /// In en, this message translates to:
  /// **'Connectors'**
  String get settingsDevTabConnectors;

  /// No description provided for @settingsDevTabAiConfig.
  ///
  /// In en, this message translates to:
  /// **'AI Configuration'**
  String get settingsDevTabAiConfig;

  /// No description provided for @settingsConnectorFallbackName.
  ///
  /// In en, this message translates to:
  /// **'Connector'**
  String get settingsConnectorFallbackName;

  /// No description provided for @walletSectionStatus.
  ///
  /// In en, this message translates to:
  /// **'Status'**
  String get walletSectionStatus;

  /// No description provided for @walletSectionIdentity.
  ///
  /// In en, this message translates to:
  /// **'Identity'**
  String get walletSectionIdentity;

  /// No description provided for @walletSectionActivity.
  ///
  /// In en, this message translates to:
  /// **'Activity'**
  String get walletSectionActivity;

  /// No description provided for @creditsLedgerLabel.
  ///
  /// In en, this message translates to:
  /// **'Transactions'**
  String get creditsLedgerLabel;

  /// No description provided for @creditsActionCreate.
  ///
  /// In en, this message translates to:
  /// **'Created agent'**
  String get creditsActionCreate;

  /// No description provided for @creditsActionFork.
  ///
  /// In en, this message translates to:
  /// **'Forked agent'**
  String get creditsActionFork;

  /// No description provided for @creditsActionForkRoyalty.
  ///
  /// In en, this message translates to:
  /// **'Royalty: agent forked'**
  String get creditsActionForkRoyalty;

  /// No description provided for @creditsActionRegenerate.
  ///
  /// In en, this message translates to:
  /// **'Regenerated image'**
  String get creditsActionRegenerate;

  /// No description provided for @creditsActionRegenerateRefund.
  ///
  /// In en, this message translates to:
  /// **'Image regeneration refund'**
  String get creditsActionRegenerateRefund;

  /// No description provided for @creditsActionToolCall.
  ///
  /// In en, this message translates to:
  /// **'Tool call'**
  String get creditsActionToolCall;

  /// No description provided for @creditsActionTopup.
  ///
  /// In en, this message translates to:
  /// **'Credit top-up'**
  String get creditsActionTopup;

  /// No description provided for @creditsActionDevGrant.
  ///
  /// In en, this message translates to:
  /// **'Developer grant'**
  String get creditsActionDevGrant;

  /// No description provided for @oauthConsentEyebrow.
  ///
  /// In en, this message translates to:
  /// **'Connect an app'**
  String get oauthConsentEyebrow;

  /// No description provided for @oauthConsentTitle.
  ///
  /// In en, this message translates to:
  /// **'{client} wants to use your Agent Tale account'**
  String oauthConsentTitle(String client);

  /// No description provided for @oauthConsentLede.
  ///
  /// In en, this message translates to:
  /// **'Approve only if you just started this from {client} yourself.'**
  String oauthConsentLede(String client);

  /// No description provided for @oauthConsentUnknownClient.
  ///
  /// In en, this message translates to:
  /// **'An app'**
  String get oauthConsentUnknownClient;

  /// No description provided for @oauthConsentAppLabel.
  ///
  /// In en, this message translates to:
  /// **'App'**
  String get oauthConsentAppLabel;

  /// No description provided for @oauthConsentReturnLabel.
  ///
  /// In en, this message translates to:
  /// **'Sends you back to'**
  String get oauthConsentReturnLabel;

  /// No description provided for @oauthConsentReturnThisDevice.
  ///
  /// In en, this message translates to:
  /// **'An app on this computer'**
  String get oauthConsentReturnThisDevice;

  /// No description provided for @oauthConsentReturnRemote.
  ///
  /// In en, this message translates to:
  /// **'A server on the internet. Make sure you recognise it.'**
  String get oauthConsentReturnRemote;

  /// No description provided for @oauthConsentAccountLabel.
  ///
  /// In en, this message translates to:
  /// **'Account'**
  String get oauthConsentAccountLabel;

  /// No description provided for @oauthConsentDurationLabel.
  ///
  /// In en, this message translates to:
  /// **'Access'**
  String get oauthConsentDurationLabel;

  /// No description provided for @oauthConsentDurationValue.
  ///
  /// In en, this message translates to:
  /// **'Until you revoke it. If it goes unused for 30 days, it ends on its own.'**
  String get oauthConsentDurationValue;

  /// No description provided for @oauthConsentGrantsHeading.
  ///
  /// In en, this message translates to:
  /// **'What it will be able to do'**
  String get oauthConsentGrantsHeading;

  /// No description provided for @oauthConsentGrantsIntro.
  ///
  /// In en, this message translates to:
  /// **'Use Agent Tale\'s assistant tools on your behalf:'**
  String get oauthConsentGrantsIntro;

  /// No description provided for @oauthConsentGrantAgents.
  ///
  /// In en, this message translates to:
  /// **'Search, create and fork agents'**
  String get oauthConsentGrantAgents;

  /// No description provided for @oauthConsentGrantChat.
  ///
  /// In en, this message translates to:
  /// **'Chat with agents'**
  String get oauthConsentGrantChat;

  /// No description provided for @oauthConsentGrantLibrary.
  ///
  /// In en, this message translates to:
  /// **'Manage your library'**
  String get oauthConsentGrantLibrary;

  /// No description provided for @oauthConsentGrantCredits.
  ///
  /// In en, this message translates to:
  /// **'Read your credit balance'**
  String get oauthConsentGrantCredits;

  /// No description provided for @oauthConsentGrantLegend.
  ///
  /// In en, this message translates to:
  /// **'Run Legend workflows'**
  String get oauthConsentGrantLegend;

  /// No description provided for @oauthConsentGrantLore.
  ///
  /// In en, this message translates to:
  /// **'Search your Lore and memory'**
  String get oauthConsentGrantLore;

  /// No description provided for @oauthConsentGrantToolsets.
  ///
  /// In en, this message translates to:
  /// **'Call the tools of the toolsets you have added (MCP connections, imported APIs)'**
  String get oauthConsentGrantToolsets;

  /// No description provided for @oauthConsentCreditsWarning.
  ///
  /// In en, this message translates to:
  /// **'This includes actions that spend your credits, such as creating agents or running workflows.'**
  String get oauthConsentCreditsWarning;

  /// No description provided for @oauthConsentApprove.
  ///
  /// In en, this message translates to:
  /// **'Approve'**
  String get oauthConsentApprove;

  /// No description provided for @oauthConsentDeny.
  ///
  /// In en, this message translates to:
  /// **'Deny'**
  String get oauthConsentDeny;

  /// No description provided for @oauthConsentDecisionFailed.
  ///
  /// In en, this message translates to:
  /// **'That didn\'t go through. Try again.'**
  String get oauthConsentDecisionFailed;

  /// No description provided for @oauthConsentLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t load this connection request.'**
  String get oauthConsentLoadFailed;

  /// No description provided for @oauthConsentLoadFailedDetail.
  ///
  /// In en, this message translates to:
  /// **'Check your connection, then try again.'**
  String get oauthConsentLoadFailedDetail;

  /// No description provided for @oauthConsentRetry.
  ///
  /// In en, this message translates to:
  /// **'Try again'**
  String get oauthConsentRetry;

  /// No description provided for @oauthConsentExpiredMessage.
  ///
  /// In en, this message translates to:
  /// **'This link has expired.'**
  String get oauthConsentExpiredMessage;

  /// No description provided for @oauthConsentExpiredDetail.
  ///
  /// In en, this message translates to:
  /// **'It may have timed out or already been used. Start the connection again from Claude.'**
  String get oauthConsentExpiredDetail;

  /// No description provided for @oauthConsentApprovedTitle.
  ///
  /// In en, this message translates to:
  /// **'Done. You can return to {client}.'**
  String oauthConsentApprovedTitle(String client);

  /// No description provided for @oauthConsentDeniedTitle.
  ///
  /// In en, this message translates to:
  /// **'Denied. You can return to {client}.'**
  String oauthConsentDeniedTitle(String client);

  /// No description provided for @oauthConsentDoneDetail.
  ///
  /// In en, this message translates to:
  /// **'Sending you back now. If this tab stays open, you can close it.'**
  String get oauthConsentDoneDetail;

  /// No description provided for @settingsDevTabClaude.
  ///
  /// In en, this message translates to:
  /// **'Claude'**
  String get settingsDevTabClaude;

  /// No description provided for @settingsClaudeConnectSection.
  ///
  /// In en, this message translates to:
  /// **'Connect'**
  String get settingsClaudeConnectSection;

  /// No description provided for @settingsClaudeConnectLede.
  ///
  /// In en, this message translates to:
  /// **'Use Agent Tale\'s tools from Claude Code or Claude Desktop.'**
  String get settingsClaudeConnectLede;

  /// No description provided for @settingsClaudeCopyCommand.
  ///
  /// In en, this message translates to:
  /// **'Copy command'**
  String get settingsClaudeCopyCommand;

  /// No description provided for @settingsClaudeCommandCopied.
  ///
  /// In en, this message translates to:
  /// **'Command copied'**
  String get settingsClaudeCommandCopied;

  /// No description provided for @settingsClaudeAuthStep.
  ///
  /// In en, this message translates to:
  /// **'Then in Claude Code run /mcp → agenttale → Authenticate, and approve in the browser.'**
  String get settingsClaudeAuthStep;

  /// No description provided for @settingsClaudeDesktopNote.
  ///
  /// In en, this message translates to:
  /// **'Claude Desktop: Settings → Connectors → Add custom connector, same URL.'**
  String get settingsClaudeDesktopNote;

  /// No description provided for @settingsClaudeApiKeyHint.
  ///
  /// In en, this message translates to:
  /// **'Prefer an API key? Create one under API Keys and add {flag} to the command.'**
  String settingsClaudeApiKeyHint(String flag);

  /// No description provided for @settingsClaudeAppsSection.
  ///
  /// In en, this message translates to:
  /// **'Connected apps'**
  String get settingsClaudeAppsSection;

  /// No description provided for @settingsClaudeAppsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No apps connected yet.'**
  String get settingsClaudeAppsEmpty;

  /// No description provided for @settingsClaudeAppsError.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t load your connected apps.'**
  String get settingsClaudeAppsError;

  /// No description provided for @settingsClaudeAppsSignedOut.
  ///
  /// In en, this message translates to:
  /// **'Sign in to see the apps connected to your account.'**
  String get settingsClaudeAppsSignedOut;

  /// No description provided for @settingsClaudeConnectedOn.
  ///
  /// In en, this message translates to:
  /// **'Connected {date}'**
  String settingsClaudeConnectedOn(String date);

  /// No description provided for @settingsClaudeLastUsed.
  ///
  /// In en, this message translates to:
  /// **'Last used {when}'**
  String settingsClaudeLastUsed(String when);

  /// No description provided for @settingsClaudeNotUsedYet.
  ///
  /// In en, this message translates to:
  /// **'Not used yet'**
  String get settingsClaudeNotUsedYet;

  /// No description provided for @settingsClaudeJustNow.
  ///
  /// In en, this message translates to:
  /// **'just now'**
  String get settingsClaudeJustNow;

  /// No description provided for @settingsClaudeMinutesAgo.
  ///
  /// In en, this message translates to:
  /// **'{count}m ago'**
  String settingsClaudeMinutesAgo(int count);

  /// No description provided for @settingsClaudeHoursAgo.
  ///
  /// In en, this message translates to:
  /// **'{count}h ago'**
  String settingsClaudeHoursAgo(int count);

  /// No description provided for @settingsClaudeDaysAgo.
  ///
  /// In en, this message translates to:
  /// **'{count}d ago'**
  String settingsClaudeDaysAgo(int count);

  /// No description provided for @settingsClaudeDisconnect.
  ///
  /// In en, this message translates to:
  /// **'Disconnect'**
  String get settingsClaudeDisconnect;

  /// No description provided for @settingsClaudeDisconnectTitle.
  ///
  /// In en, this message translates to:
  /// **'Disconnect {client}?'**
  String settingsClaudeDisconnectTitle(String client);

  /// No description provided for @settingsClaudeDisconnectBody.
  ///
  /// In en, this message translates to:
  /// **'{client} loses access right away and can\'t start new sessions. A token it already holds expires within an hour.'**
  String settingsClaudeDisconnectBody(String client);

  /// No description provided for @settingsClaudeDisconnected.
  ///
  /// In en, this message translates to:
  /// **'{client} disconnected'**
  String settingsClaudeDisconnected(String client);

  /// No description provided for @settingsClaudeDisconnectFailed.
  ///
  /// In en, this message translates to:
  /// **'Couldn\'t disconnect. Try again.'**
  String get settingsClaudeDisconnectFailed;

  /// Product name of the Finter Tail app (Customer Inside + campaigns). Shown in its shell and browser tab.
  ///
  /// In en, this message translates to:
  /// **'Finter Tail'**
  String get finterTailName;

  /// Placeholder sentence on the Finter Tail screens that are not built yet.
  ///
  /// In en, this message translates to:
  /// **'Finter Tail is being built. Customers and campaigns will appear here.'**
  String get finterTailSoon;

  /// Sidebar group label for the apps that run on Agent Tale (Finter Tail).
  ///
  /// In en, this message translates to:
  /// **'Apps'**
  String get navGroupApps;

  /// Sidebar entry that opens the Finter Tail app.
  ///
  /// In en, this message translates to:
  /// **'Finter Tail'**
  String get navFinterTail;

  /// Sidebar entry that opens the Embassy page (cross-node jobs, approvals, links, node registration).
  ///
  /// In en, this message translates to:
  /// **'Embassy'**
  String get navEmbassy;

  /// Placeholder for a Finter Tail section that is not built yet.
  ///
  /// In en, this message translates to:
  /// **'{section} is being built. It will appear here when it is ready.'**
  String finterSectionSoon(String section);

  /// Field label on Finter Tail onboarding.
  ///
  /// In en, this message translates to:
  /// **'Business name'**
  String get finterBusinessNameLabel;

  /// Validation error on Finter Tail onboarding.
  ///
  /// In en, this message translates to:
  /// **'Enter the business name.'**
  String get finterBusinessNameRequired;

  /// Button on Finter Tail onboarding.
  ///
  /// In en, this message translates to:
  /// **'Create business'**
  String get finterCreateBusiness;

  /// Error on Finter Tail onboarding.
  ///
  /// In en, this message translates to:
  /// **'The business could not be created.'**
  String get finterCreateFailed;

  /// Error under the Add branch form on Finter Tail's Businesses page.
  ///
  /// In en, this message translates to:
  /// **'The branch could not be added.'**
  String get finterBranchCreateFailed;

  /// Heading of yesterday's KPIs.
  ///
  /// In en, this message translates to:
  /// **'Yesterday'**
  String get finterYesterday;

  /// KPI label.
  ///
  /// In en, this message translates to:
  /// **'Revenue'**
  String get finterKpiRevenue;

  /// KPI label.
  ///
  /// In en, this message translates to:
  /// **'Receipts'**
  String get finterKpiReceipts;

  /// Empty state when a sales summary has no receipts.
  ///
  /// In en, this message translates to:
  /// **'No sales in this range yet. Connect your till to start.'**
  String get finterNoSales;

  /// Customer segment filter: all.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get finterSegmentAll;

  /// Customer segment.
  ///
  /// In en, this message translates to:
  /// **'New'**
  String get finterSegmentNew;

  /// Customer segment.
  ///
  /// In en, this message translates to:
  /// **'Regular'**
  String get finterSegmentRegular;

  /// Customer segment.
  ///
  /// In en, this message translates to:
  /// **'VIP'**
  String get finterSegmentVip;

  /// Customer segment.
  ///
  /// In en, this message translates to:
  /// **'Lost'**
  String get finterSegmentLost;

  /// Customer segment.
  ///
  /// In en, this message translates to:
  /// **'One-time'**
  String get finterSegmentOneTime;

  /// Empty Customers list.
  ///
  /// In en, this message translates to:
  /// **'No customers yet. Card payments create them as sales come in.'**
  String get finterCustomersEmpty;

  /// Label in the customer profile.
  ///
  /// In en, this message translates to:
  /// **'Visits'**
  String get finterCustomerVisitsLabel;

  /// Label in the customer profile.
  ///
  /// In en, this message translates to:
  /// **'Last seen'**
  String get finterCustomerLastSeenLabel;

  /// Label in the customer profile.
  ///
  /// In en, this message translates to:
  /// **'First seen'**
  String get finterCustomerFirstSeen;

  /// Label in the customer profile.
  ///
  /// In en, this message translates to:
  /// **'Total spend'**
  String get finterCustomerSpend;

  /// Sales range tab.
  ///
  /// In en, this message translates to:
  /// **'7 days'**
  String get finterRange7;

  /// Sales range tab.
  ///
  /// In en, this message translates to:
  /// **'30 days'**
  String get finterRange30;

  /// Sales panel title.
  ///
  /// In en, this message translates to:
  /// **'Top products'**
  String get finterSalesTopProducts;

  /// Fallback name of a product missing from the catalog.
  ///
  /// In en, this message translates to:
  /// **'Product #{id}'**
  String finterProductUnknown(int id);

  /// Settings panel title.
  ///
  /// In en, this message translates to:
  /// **'Business'**
  String get finterSettingsBusiness;

  /// Settings row.
  ///
  /// In en, this message translates to:
  /// **'Time zone'**
  String get finterSettingsTimezone;

  /// Settings row.
  ///
  /// In en, this message translates to:
  /// **'Business day starts'**
  String get finterSettingsDayStart;

  /// Settings panel title.
  ///
  /// In en, this message translates to:
  /// **'Branches'**
  String get finterSettingsBranches;

  /// Empty branches list.
  ///
  /// In en, this message translates to:
  /// **'No branches yet.'**
  String get finterSettingsBranchesEmpty;

  /// Settings panel title.
  ///
  /// In en, this message translates to:
  /// **'Team'**
  String get finterSettingsMembers;

  /// Member role.
  ///
  /// In en, this message translates to:
  /// **'Owner'**
  String get finterRoleOwner;

  /// Member role.
  ///
  /// In en, this message translates to:
  /// **'Manager'**
  String get finterRoleManager;

  /// Member role.
  ///
  /// In en, this message translates to:
  /// **'Cashier'**
  String get finterRoleCashier;

  /// Accessible name of the shell sidebar navigation region.
  ///
  /// In en, this message translates to:
  /// **'Main menu'**
  String get shellMainNav;

  /// Sidebar brand wordmark (Kenar Notu shell).
  ///
  /// In en, this message translates to:
  /// **'Agent Tale'**
  String get shellBrandWordmark;

  /// Mono byline under the sidebar wordmark.
  ///
  /// In en, this message translates to:
  /// **'BY TAIL & TALE'**
  String get shellBrandByline;

  /// Brand monogram shown in the collapsed sidebar rail.
  ///
  /// In en, this message translates to:
  /// **'AT'**
  String get shellBrandMonogram;

  /// Sidebar search button label; opens global search.
  ///
  /// In en, this message translates to:
  /// **'Search or go to'**
  String get shellSearchLabel;

  /// Keyboard shortcut hint on the sidebar search button.
  ///
  /// In en, this message translates to:
  /// **'Ctrl K'**
  String get shellSearchShortcut;

  /// Accessible name / tooltip of the sidebar search button.
  ///
  /// In en, this message translates to:
  /// **'Search or go to (Ctrl K)'**
  String get shellSearchSemantics;

  /// Sidebar row that collapses the sidebar to an icon rail.
  ///
  /// In en, this message translates to:
  /// **'Collapse menu'**
  String get shellCollapseMenu;

  /// Sidebar rail control that expands the sidebar again.
  ///
  /// In en, this message translates to:
  /// **'Expand menu'**
  String get shellExpandMenu;

  /// Accessible name of a nav item whose module is not built yet.
  ///
  /// In en, this message translates to:
  /// **'{label}, planned'**
  String shellNavPlannedSemantics(String label);

  /// Accessible name of a nav item that carries a pending-count badge.
  ///
  /// In en, this message translates to:
  /// **'{label}, {count} pending'**
  String shellNavBadgeSemantics(String label, int count);

  /// Credit balance in the sidebar account button and menu; credits is pre-formatted.
  ///
  /// In en, this message translates to:
  /// **'{credits} CR'**
  String shellCreditsAmount(String credits);

  /// Accessible name of the sidebar account button.
  ///
  /// In en, this message translates to:
  /// **'Account: {name}, {credits} CR'**
  String shellAccountSemantics(String name, String credits);

  /// Accessible name of the account menu.
  ///
  /// In en, this message translates to:
  /// **'Account'**
  String get shellAccountMenu;

  /// Short wallet address and chain in the account menu header.
  ///
  /// In en, this message translates to:
  /// **'{wallet} · Monad'**
  String shellWalletNetwork(String wallet);

  /// Account menu item that opens the user's public profile.
  ///
  /// In en, this message translates to:
  /// **'Public profile'**
  String get shellPublicProfile;

  /// Mono heading of the assistant column.
  ///
  /// In en, this message translates to:
  /// **'DUNGEON MASTER'**
  String get shellAssistantLabel;

  /// Assistant column rail button that opens the column.
  ///
  /// In en, this message translates to:
  /// **'Open Dungeon Master'**
  String get shellAssistantOpen;

  /// Assistant column header button that closes the column.
  ///
  /// In en, this message translates to:
  /// **'Close Dungeon Master'**
  String get shellAssistantClose;

  /// Product name in the Finter sidebar brand block.
  ///
  /// In en, this message translates to:
  /// **'Finter Tail'**
  String get finterShellBrand;

  /// Mono byline under the Finter brand.
  ///
  /// In en, this message translates to:
  /// **'BY TAIL & TALE'**
  String get finterShellByline;

  /// Accessible name of the Finter brand block (opens Today).
  ///
  /// In en, this message translates to:
  /// **'Finter Tail home'**
  String get finterShellHome;

  /// Accessible name of the Finter sidebar.
  ///
  /// In en, this message translates to:
  /// **'Finter Tail menu'**
  String get finterShellMenu;

  /// Back row above the Finter brand (web host only).
  ///
  /// In en, this message translates to:
  /// **'Agent Tale'**
  String get finterShellBack;

  /// Accessible name of the back row / narrow back button.
  ///
  /// In en, this message translates to:
  /// **'Back to Agent Tale'**
  String get finterShellBackLabel;

  /// Sidebar group label (Today, Customers, Campaigns, Sales).
  ///
  /// In en, this message translates to:
  /// **'DAILY'**
  String get finterShellGroupDaily;

  /// Sidebar group label (Agent, Till card, Settings).
  ///
  /// In en, this message translates to:
  /// **'SETUP'**
  String get finterShellGroupSetup;

  /// Finter section name.
  ///
  /// In en, this message translates to:
  /// **'Today'**
  String get finterShellNavToday;

  /// Finter section name.
  ///
  /// In en, this message translates to:
  /// **'Customers'**
  String get finterShellNavCustomers;

  /// Finter section name.
  ///
  /// In en, this message translates to:
  /// **'Campaigns'**
  String get finterShellNavCampaigns;

  /// Finter section name.
  ///
  /// In en, this message translates to:
  /// **'Sales'**
  String get finterShellNavSales;

  /// Finter section name.
  ///
  /// In en, this message translates to:
  /// **'Agent'**
  String get finterShellNavAgent;

  /// Finter section name.
  ///
  /// In en, this message translates to:
  /// **'Till card'**
  String get finterShellNavTill;

  /// Finter section name.
  ///
  /// In en, this message translates to:
  /// **'Settings'**
  String get finterShellNavSettings;

  /// Finter section name (opened from the till card in the sidebar).
  ///
  /// In en, this message translates to:
  /// **'Devices'**
  String get finterShellNavDevices;

  /// Finter section name (opened from the business card in the sidebar).
  ///
  /// In en, this message translates to:
  /// **'Businesses'**
  String get finterShellNavBusinesses;

  /// Accessible name of the Today nav row with its badge.
  ///
  /// In en, this message translates to:
  /// **'{section}, {count} offers waiting'**
  String finterShellBadgeDecisions(String section, int count);

  /// Accessible name of the Campaigns nav row with its badge.
  ///
  /// In en, this message translates to:
  /// **'{section}, {count} campaigns live'**
  String finterShellBadgeLive(String section, int count);

  /// Second line of the sidebar business card.
  ///
  /// In en, this message translates to:
  /// **'{branch} branch'**
  String finterShellBranch(String branch);

  /// Accessible name of the sidebar business card.
  ///
  /// In en, this message translates to:
  /// **'Business: {name}, {branch} branch. Switch business'**
  String finterShellBusinessCard(String name, String branch);

  /// Accessible name of the sidebar business card when there is no branch.
  ///
  /// In en, this message translates to:
  /// **'Business: {name}. Switch business'**
  String finterShellBusinessCardNoBranch(String name);

  /// Sidebar till card title; till is the device name (e.g. Kasa 1).
  ///
  /// In en, this message translates to:
  /// **'{till} online'**
  String finterShellTillConnected(String till);

  /// Sidebar till card title when the till is not connected.
  ///
  /// In en, this message translates to:
  /// **'{till} offline'**
  String finterShellTillOffline(String till);

  /// Mono line of the sidebar till card.
  ///
  /// In en, this message translates to:
  /// **'LAST SALE {time}'**
  String finterShellLastReceipt(String time);

  /// Accessible name of the sidebar till card.
  ///
  /// In en, this message translates to:
  /// **'{status}, last receipt {time}. Open devices'**
  String finterShellTillCard(String status, String time);

  /// Label of the section select in the narrow top bar.
  ///
  /// In en, this message translates to:
  /// **'Section'**
  String get finterShellSection;

  /// Service-down state title.
  ///
  /// In en, this message translates to:
  /// **'Finter can\'t be reached right now'**
  String get finterStateDownTitle;

  /// Service-down state body.
  ///
  /// In en, this message translates to:
  /// **'Your data is safe; only the screen couldn\'t load. The till keeps issuing receipts, and the cards come back once the connection does.'**
  String get finterStateDownBody;

  /// Kicker of the dashed developer hint box.
  ///
  /// In en, this message translates to:
  /// **'FOR DEVELOPERS'**
  String get finterStateDevKicker;

  /// Developer hint; profile is rendered as a code span.
  ///
  /// In en, this message translates to:
  /// **'finter-service didn\'t respond. Start the stack with the {profile} profile and try again.'**
  String finterStateDevHint(String profile);

  /// Retry button of a Finter state.
  ///
  /// In en, this message translates to:
  /// **'Try again'**
  String get finterStateRetry;

  /// Secondary button of the service-down state (web host only).
  ///
  /// In en, this message translates to:
  /// **'Back to Agent Tale'**
  String get finterStateBack;

  /// Countdown next to the retry button.
  ///
  /// In en, this message translates to:
  /// **'Retrying by itself in {seconds} s'**
  String finterStateAutoRetry(int seconds);

  /// Generic failure state title (not a 401 or service-down).
  ///
  /// In en, this message translates to:
  /// **'Finter data couldn\'t be loaded'**
  String get finterStateFailedTitle;

  /// Generic failure state body.
  ///
  /// In en, this message translates to:
  /// **'Try again in a moment. If it keeps happening, the service log says why.'**
  String get finterStateFailedBody;

  /// Inline error inside a screen (FinterLoader).
  ///
  /// In en, this message translates to:
  /// **'This part couldn\'t be loaded.'**
  String get finterStateSectionFailed;

  /// Accessible name of the loading indicator.
  ///
  /// In en, this message translates to:
  /// **'Loading'**
  String get finterStateLoading;

  /// Sign-in card title.
  ///
  /// In en, this message translates to:
  /// **'Sign in to look at your till'**
  String get finterStateSignInTitle;

  /// Sign-in card body.
  ///
  /// In en, this message translates to:
  /// **'No wallet needed. Sign in with your Agent Tale account or your email.'**
  String get finterStateSignInBody;

  /// Sign-in card primary button.
  ///
  /// In en, this message translates to:
  /// **'Continue with Google'**
  String get finterStateSignInGoogle;

  /// Sign-in card secondary button.
  ///
  /// In en, this message translates to:
  /// **'Continue with email'**
  String get finterStateSignInEmail;

  /// Sign-in card outline button.
  ///
  /// In en, this message translates to:
  /// **'Connect a wallet'**
  String get finterStateSignInWallet;

  /// No-business state title.
  ///
  /// In en, this message translates to:
  /// **'Add your business'**
  String get finterStateNoBizTitle;

  /// No-business state body.
  ///
  /// In en, this message translates to:
  /// **'Finter works per business. A name and a type are enough; you connect the till in the next step.'**
  String get finterStateNoBizBody;

  /// Business name field label.
  ///
  /// In en, this message translates to:
  /// **'Business name'**
  String get finterStateNoBizName;

  /// Business name field placeholder.
  ///
  /// In en, this message translates to:
  /// **'e.g. Selin\'s Cafe'**
  String get finterStateNoBizNameHint;

  /// Validation error of the business name field.
  ///
  /// In en, this message translates to:
  /// **'Enter the business name.'**
  String get finterStateNoBizNameRequired;

  /// Business type select label.
  ///
  /// In en, this message translates to:
  /// **'Business type'**
  String get finterStateNoBizType;

  /// Help line under the business type select.
  ///
  /// In en, this message translates to:
  /// **'The type sets the product categories and the language of the suggestions.'**
  String get finterStateNoBizTypeHelp;

  /// Business type option.
  ///
  /// In en, this message translates to:
  /// **'Cafe'**
  String get finterStateBizTypeCafe;

  /// Business type option.
  ///
  /// In en, this message translates to:
  /// **'Bakery'**
  String get finterStateBizTypeBakery;

  /// Business type option.
  ///
  /// In en, this message translates to:
  /// **'Grocery'**
  String get finterStateBizTypeMarket;

  /// Business type option.
  ///
  /// In en, this message translates to:
  /// **'Restaurant'**
  String get finterStateBizTypeRestaurant;

  /// No-business state submit button.
  ///
  /// In en, this message translates to:
  /// **'Create the business'**
  String get finterStateNoBizCreate;

  /// Error when POST /businesses fails.
  ///
  /// In en, this message translates to:
  /// **'The business couldn\'t be created.'**
  String get finterStateNoBizFailed;

  /// Onboarding step 1 title.
  ///
  /// In en, this message translates to:
  /// **'Add your business'**
  String get finterStateStep1Title;

  /// Onboarding step 1 body.
  ///
  /// In en, this message translates to:
  /// **'Name, type, time zone.'**
  String get finterStateStep1Body;

  /// Onboarding step 2 title.
  ///
  /// In en, this message translates to:
  /// **'Connect your till'**
  String get finterStateStep2Title;

  /// Onboarding step 2 body.
  ///
  /// In en, this message translates to:
  /// **'Open Finter on the Android ÖKC device and enter the code.'**
  String get finterStateStep2Body;

  /// Onboarding step 3 title.
  ///
  /// In en, this message translates to:
  /// **'Let the first receipts come in'**
  String get finterStateStep3Title;

  /// Onboarding step 3 body.
  ///
  /// In en, this message translates to:
  /// **'Suggestions get stronger with six weeks of data; sales show up right away.'**
  String get finterStateStep3Body;

  /// No-sales state title.
  ///
  /// In en, this message translates to:
  /// **'Till connected, waiting for the first receipt'**
  String get finterStateEmptyTitle;

  /// No-sales state body.
  ///
  /// In en, this message translates to:
  /// **'Revenue and receipt count appear here after your first sale. Customers come with card payments, suggestions with a few weeks of data.'**
  String get finterStateEmptyBody;

  /// No-sales checklist item (done).
  ///
  /// In en, this message translates to:
  /// **'Business created'**
  String get finterStateEmptyBusiness;

  /// No-sales checklist item (done); till is the device name.
  ///
  /// In en, this message translates to:
  /// **'{till} connected'**
  String finterStateEmptyTill(String till);

  /// No-sales checklist item (pending).
  ///
  /// In en, this message translates to:
  /// **'First receipt'**
  String get finterStateEmptyReceipt;

  /// Trailing note of a pending checklist item.
  ///
  /// In en, this message translates to:
  /// **'waiting'**
  String get finterStateEmptyWaiting;

  /// Customers page title.
  ///
  /// In en, this message translates to:
  /// **'Customers'**
  String get finterCustomersTitle;

  /// Customers page lede.
  ///
  /// In en, this message translates to:
  /// **'Every customer who pays by card shows up under an alias. You see who comes how often; not even Finter knows who they are.'**
  String get finterCustomersLede;

  /// Campaigns page title.
  ///
  /// In en, this message translates to:
  /// **'Campaigns'**
  String get finterCampaignsTitle;

  /// Campaigns page lede.
  ///
  /// In en, this message translates to:
  /// **'Every campaign is measured for 14 days. What works stays; what doesn\'t switches itself off.'**
  String get finterCampaignsLede;

  /// Sales page title.
  ///
  /// In en, this message translates to:
  /// **'Sales'**
  String get finterSalesTitle;

  /// Sales page lede (generic; the screen may replace it with a data sentence).
  ///
  /// In en, this message translates to:
  /// **'Revenue by day, hour and product. Cash is included.'**
  String get finterSalesLede;

  /// Agent page title.
  ///
  /// In en, this message translates to:
  /// **'Agent'**
  String get finterAgentTitle;

  /// Agent page lede.
  ///
  /// In en, this message translates to:
  /// **'Ask about your receipts and set the limits the suggestions stay within.'**
  String get finterAgentLede;

  /// Till card page title.
  ///
  /// In en, this message translates to:
  /// **'Till card'**
  String get finterTillTitle;

  /// Till card page lede.
  ///
  /// In en, this message translates to:
  /// **'The card the cashier sees before taking payment. One sentence, one button; ignored, it closes in 8 seconds.'**
  String get finterTillLede;

  /// Devices page title.
  ///
  /// In en, this message translates to:
  /// **'Devices'**
  String get finterDevicesTitle;

  /// Devices page lede.
  ///
  /// In en, this message translates to:
  /// **'The tills your receipts come from and the tablet you approve decisions on.'**
  String get finterDevicesLede;

  /// Businesses page title.
  ///
  /// In en, this message translates to:
  /// **'Businesses'**
  String get finterBusinessesTitle;

  /// Businesses page lede.
  ///
  /// In en, this message translates to:
  /// **'Pick which business and branch you\'re looking at. Every page opens for the branch you pick.'**
  String get finterBusinessesLede;

  /// Settings page title.
  ///
  /// In en, this message translates to:
  /// **'Settings'**
  String get finterSettingsTitle;

  /// Settings page lede.
  ///
  /// In en, this message translates to:
  /// **'Business details, team and privacy.'**
  String get finterSettingsLede;

  /// Agent page: accessible name of the tab strip.
  ///
  /// In en, this message translates to:
  /// **'Agent sections'**
  String get finterAgentTabsLabel;

  /// Agent page tab.
  ///
  /// In en, this message translates to:
  /// **'Chat'**
  String get finterAgentTabChat;

  /// Agent page tab.
  ///
  /// In en, this message translates to:
  /// **'Rules'**
  String get finterAgentTabRules;

  /// Agent page tab: what the agent learned from finished campaigns.
  ///
  /// In en, this message translates to:
  /// **'Lesson notes'**
  String get finterAgentTabNotes;

  /// Agent chat: link on a suggestion card, opens Today.
  ///
  /// In en, this message translates to:
  /// **'Add to Today as a decision'**
  String get finterAgentAddToToday;

  /// Agent chat: reveals the arithmetic behind a suggestion.
  ///
  /// In en, this message translates to:
  /// **'Show the math'**
  String get finterAgentShowMath;

  /// Agent chat: hides the arithmetic again.
  ///
  /// In en, this message translates to:
  /// **'Hide the math'**
  String get finterAgentHideMath;

  /// Agent chat: accessible name of the question input.
  ///
  /// In en, this message translates to:
  /// **'Ask the agent'**
  String get finterAgentComposerLabel;

  /// Agent chat: placeholder of the question input.
  ///
  /// In en, this message translates to:
  /// **'Ask about your receipts'**
  String get finterAgentComposerHint;

  /// Agent chat: send button.
  ///
  /// In en, this message translates to:
  /// **'Send'**
  String get finterAgentSend;

  /// Agent chat: the agent's reply to a new question while there is no agent backend yet.
  ///
  /// In en, this message translates to:
  /// **'I\'ve noted your question. The answer will appear here once the agent is connected to this business\'s receipts.'**
  String get finterAgentOfflineReply;

  /// Agent rules: section title.
  ///
  /// In en, this message translates to:
  /// **'Limits'**
  String get finterAgentLimitsTitle;

  /// Agent rules: limit name.
  ///
  /// In en, this message translates to:
  /// **'Highest discount'**
  String get finterAgentMaxDiscount;

  /// Agent rules: limit description.
  ///
  /// In en, this message translates to:
  /// **'No suggestion above this rate is ever made.'**
  String get finterAgentMaxDiscountDesc;

  /// Agent rules: limit name.
  ///
  /// In en, this message translates to:
  /// **'Daily decision limit'**
  String get finterAgentDailyCap;

  /// Agent rules: limit description.
  ///
  /// In en, this message translates to:
  /// **'The most suggestions you get in one day.'**
  String get finterAgentDailyCapDesc;

  /// Agent rules: limit name.
  ///
  /// In en, this message translates to:
  /// **'Wait after a no'**
  String get finterAgentSnooze;

  /// Agent rules: limit description.
  ///
  /// In en, this message translates to:
  /// **'A topic you turn down won\'t come back for this long.'**
  String get finterAgentSnoozeDesc;

  /// Agent rules: a percentage value (Turkish puts % first).
  ///
  /// In en, this message translates to:
  /// **'{value}%'**
  String finterAgentPercent(int value);

  /// Agent rules: daily card limit value.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 card} other{{count} cards}}'**
  String finterAgentCards(int count);

  /// Agent rules: wait-after-a-no value.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 day} other{{count} days}}'**
  String finterAgentDays(int count);

  /// Agent rules: accessible name of the − button.
  ///
  /// In en, this message translates to:
  /// **'Decrease {name}'**
  String finterAgentDecrease(String name);

  /// Agent rules: accessible name of the + button.
  ///
  /// In en, this message translates to:
  /// **'Increase {name}'**
  String finterAgentIncrease(String name);

  /// Agent rules: row name.
  ///
  /// In en, this message translates to:
  /// **'Morning round'**
  String get finterAgentMorningRound;

  /// Agent rules: row description.
  ///
  /// In en, this message translates to:
  /// **'At this time the agent reads the receipts and prepares the day\'s decisions.'**
  String get finterAgentMorningRoundDesc;

  /// Agent rules: accessible name of the time select.
  ///
  /// In en, this message translates to:
  /// **'Morning round time'**
  String get finterAgentMorningRoundLabel;

  /// Agent rules: section title.
  ///
  /// In en, this message translates to:
  /// **'Campaigns it may suggest'**
  String get finterAgentFamiliesTitle;

  /// Agent rules: campaign family.
  ///
  /// In en, this message translates to:
  /// **'Basket completion'**
  String get finterAgentFamilyBasket;

  /// Agent rules: campaign family description.
  ///
  /// In en, this message translates to:
  /// **'The item missing from the basket at hand'**
  String get finterAgentFamilyBasketDesc;

  /// Agent rules: campaign family.
  ///
  /// In en, this message translates to:
  /// **'Second item'**
  String get finterAgentFamilySecond;

  /// Agent rules: campaign family description.
  ///
  /// In en, this message translates to:
  /// **'A discounted add-on to a one-item basket'**
  String get finterAgentFamilySecondDesc;

  /// Agent rules: campaign family.
  ///
  /// In en, this message translates to:
  /// **'Quiet hour'**
  String get finterAgentFamilyQuiet;

  /// Agent rules: campaign family description.
  ///
  /// In en, this message translates to:
  /// **'A timed discount for empty hours'**
  String get finterAgentFamilyQuietDesc;

  /// Agent rules: campaign family.
  ///
  /// In en, this message translates to:
  /// **'Win back'**
  String get finterAgentFamilyWinBack;

  /// Agent rules: campaign family description.
  ///
  /// In en, this message translates to:
  /// **'For a customer who hasn\'t come in a long time'**
  String get finterAgentFamilyWinBackDesc;

  /// Agent rules: campaign family.
  ///
  /// In en, this message translates to:
  /// **'Thank you'**
  String get finterAgentFamilyThanks;

  /// Agent rules: campaign family description.
  ///
  /// In en, this message translates to:
  /// **'A treat for your most valuable customers'**
  String get finterAgentFamilyThanksDesc;

  /// Agent rules: campaign family.
  ///
  /// In en, this message translates to:
  /// **'Cross'**
  String get finterAgentFamilyCross;

  /// Agent rules: campaign family description.
  ///
  /// In en, this message translates to:
  /// **'A shared coupon with a neighbouring business · off in the pilot'**
  String get finterAgentFamilyCrossDesc;

  /// Agent rules: accessible name of a family's switch.
  ///
  /// In en, this message translates to:
  /// **'Suggest {name}'**
  String finterAgentFamilySwitch(String name);

  /// Agent lesson notes: intro line.
  ///
  /// In en, this message translates to:
  /// **'The lesson the agent took from each finished campaign. Later suggestions are shaped by these.'**
  String get finterAgentNotesIntro;

  /// Agent lesson note result.
  ///
  /// In en, this message translates to:
  /// **'Permanent'**
  String get finterAgentNotePermanent;

  /// Agent lesson note result.
  ///
  /// In en, this message translates to:
  /// **'Closed'**
  String get finterAgentNoteClosed;

  /// Agent lesson note result.
  ///
  /// In en, this message translates to:
  /// **'Narrowed'**
  String get finterAgentNoteNarrowed;

  /// Till card page: accessible name of the device preview.
  ///
  /// In en, this message translates to:
  /// **'Till screen preview'**
  String get finterTillPreviewLabel;

  /// Till preview top bar.
  ///
  /// In en, this message translates to:
  /// **'Cashier · {name}'**
  String finterTillCashier(String name);

  /// Till preview order header.
  ///
  /// In en, this message translates to:
  /// **'Order #{number}'**
  String finterTillOrder(String number);

  /// Till preview: quantity box of an order line.
  ///
  /// In en, this message translates to:
  /// **'{count}×'**
  String finterTillQuantity(int count);

  /// Till preview: quantity or price of a note line.
  ///
  /// In en, this message translates to:
  /// **'—'**
  String get finterTillEmptyValue;

  /// Till preview: tag on the line a Finter card added. Brand, keep upper case.
  ///
  /// In en, this message translates to:
  /// **'FINTER'**
  String get finterTillFinterTag;

  /// Till preview footer.
  ///
  /// In en, this message translates to:
  /// **'Subtotal'**
  String get finterTillSubtotal;

  /// Till preview footer.
  ///
  /// In en, this message translates to:
  /// **'Total'**
  String get finterTillTotal;

  /// Till preview payment key.
  ///
  /// In en, this message translates to:
  /// **'Cash'**
  String get finterTillCash;

  /// Till preview payment key (bank card).
  ///
  /// In en, this message translates to:
  /// **'Card'**
  String get finterTillCard;

  /// Till preview: seconds until the Finter card closes.
  ///
  /// In en, this message translates to:
  /// **'{seconds} s'**
  String finterTillCountdown(int seconds);

  /// Till preview: dismiss the Finter card.
  ///
  /// In en, this message translates to:
  /// **'Skip'**
  String get finterTillSkip;

  /// Till preview: undo an applied card.
  ///
  /// In en, this message translates to:
  /// **'Undo'**
  String get finterTillUndo;

  /// Till preview: after Skip.
  ///
  /// In en, this message translates to:
  /// **'Card closed'**
  String get finterTillClosedTitle;

  /// Till preview: after Skip.
  ///
  /// In en, this message translates to:
  /// **'It won\'t show again for this basket; the no was noted for the agent.'**
  String get finterTillClosedBody;

  /// Till preview: reopen a skipped card.
  ///
  /// In en, this message translates to:
  /// **'Show the card again'**
  String get finterTillShowAgain;

  /// Till card page: aside title.
  ///
  /// In en, this message translates to:
  /// **'Cards on the till'**
  String get finterTillCardsTitle;

  /// Till card option: times shown today; the number is bold.
  ///
  /// In en, this message translates to:
  /// **'{count} shown today'**
  String finterTillShownToday(String count);

  /// Till card option: times accepted; the number is bold.
  ///
  /// In en, this message translates to:
  /// **'{count} accepted'**
  String finterTillAccepted(String count);

  /// Till card settings: select label.
  ///
  /// In en, this message translates to:
  /// **'When the card appears'**
  String get finterTillWhen;

  /// Till card settings option.
  ///
  /// In en, this message translates to:
  /// **'Before the pay key'**
  String get finterTillWhenBeforePay;

  /// Till card settings option.
  ///
  /// In en, this message translates to:
  /// **'When the first item is scanned'**
  String get finterTillWhenFirstScan;

  /// Till card settings: select label.
  ///
  /// In en, this message translates to:
  /// **'Closes by itself'**
  String get finterTillAutoClose;

  /// Till card settings option.
  ///
  /// In en, this message translates to:
  /// **'{seconds} seconds'**
  String finterTillAutoCloseSeconds(int seconds);

  /// Till card settings option: the card stays until answered.
  ///
  /// In en, this message translates to:
  /// **'Never'**
  String get finterTillAutoCloseNever;

  /// Today page title with the owner's first name. part: morning (05-11), day (12-17), evening (18-21), other (night).
  ///
  /// In en, this message translates to:
  /// **'{part, select, morning{Good morning} day{Good afternoon} evening{Good evening} other{Hello}}, {name}'**
  String finterTodayGreeting(String part, String name);

  /// Today page title when the owner's name is unknown.
  ///
  /// In en, this message translates to:
  /// **'{part, select, morning{Good morning} day{Good afternoon} evening{Good evening} other{Hello}}'**
  String finterTodayGreetingAnon(String part);

  /// Today lede once yesterday's sales are loaded. receipts is pre-formatted (1.234); decisionsWord is finterTodayCountWord(decisions).
  ///
  /// In en, this message translates to:
  /// **'Yesterday {receipts} receipts were issued. On its morning round the agent prepared {decisions, plural, =1{one decision} other{{decisionsWord} decisions}}; nothing you don\'t approve reaches the till.'**
  String finterTodayLedeReceipts(
      String receipts, int decisions, String decisionsWord);

  /// Today lede before / without yesterday's receipt count; decisionsWord is finterTodayCountWord(decisions).
  ///
  /// In en, this message translates to:
  /// **'On its morning round the agent prepared {decisions, plural, =1{one decision} other{{decisionsWord} decisions}}; nothing you don\'t approve reaches the till.'**
  String finterTodayLedeAgent(int decisions, String decisionsWord);

  /// A small count written out (the lede says 'three decisions'); larger counts stay digits.
  ///
  /// In en, this message translates to:
  /// **'{count, select, 1{one} 2{two} 3{three} 4{four} 5{five} 6{six} 7{seven} 8{eight} 9{nine} other{{count}}}'**
  String finterTodayCountWord(String count);

  /// Today header link to the Sales section.
  ///
  /// In en, this message translates to:
  /// **'Open sales'**
  String get finterTodayOpenSales;

  /// Sub line under yesterday's revenue.
  ///
  /// In en, this message translates to:
  /// **'cash included'**
  String get finterTodayKpiRevenueSub;

  /// KPI label.
  ///
  /// In en, this message translates to:
  /// **'Average basket'**
  String get finterTodayKpiAvgBasket;

  /// KPI label of the card share cell.
  ///
  /// In en, this message translates to:
  /// **'Card / cash'**
  String get finterTodayKpiCardCash;

  /// A whole percentage (Turkish puts the sign first: %55).
  ///
  /// In en, this message translates to:
  /// **'{value}%'**
  String finterTodayPercent(int value);

  /// Screen-reader label of the card / cash bar.
  ///
  /// In en, this message translates to:
  /// **'Card {card} percent, cash {cash} percent'**
  String finterTodayCardShareAria(int card, int cash);

  /// Section title.
  ///
  /// In en, this message translates to:
  /// **'Today\'s decisions'**
  String get finterTodayDecisionsTitle;

  /// Mono kicker above a decision's reason. Upper case.
  ///
  /// In en, this message translates to:
  /// **'EVIDENCE'**
  String get finterTodayEvidence;

  /// Decision card primary button.
  ///
  /// In en, this message translates to:
  /// **'Approve'**
  String get finterTodayApprove;

  /// Decision card secondary button.
  ///
  /// In en, this message translates to:
  /// **'Not now'**
  String get finterTodayNotNow;

  /// Link inside a decision's result box.
  ///
  /// In en, this message translates to:
  /// **'Undo'**
  String get finterTodayUndo;

  /// Result after 'Not now'.
  ///
  /// In en, this message translates to:
  /// **'No card on this topic for seven days.'**
  String get finterTodayDismissed;

  /// Panel title: campaigns live at the till.
  ///
  /// In en, this message translates to:
  /// **'Running at the till'**
  String get finterTodayRunningTitle;

  /// Panel link to the Campaigns section.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get finterTodayAll;

  /// Mono status of a running campaign. Upper case.
  ///
  /// In en, this message translates to:
  /// **'MEASURING DAY {day}/{total}'**
  String finterTodayMeasureDay(int day, int total);

  /// Panel title.
  ///
  /// In en, this message translates to:
  /// **'The agent\'s morning round'**
  String get finterTodayRoundTitle;

  /// Panel link to the Agent section.
  ///
  /// In en, this message translates to:
  /// **'Go to the agent'**
  String get finterTodayGoToAgent;

  /// Customer search placeholder.
  ///
  /// In en, this message translates to:
  /// **'Search like #A7'**
  String get finterCustomersSearchHint;

  /// Accessible name of the customer search.
  ///
  /// In en, this message translates to:
  /// **'Search pseudonyms'**
  String get finterCustomersSearchLabel;

  /// Privacy notice above the segment chips.
  ///
  /// In en, this message translates to:
  /// **'The card number is masked on the device; Finter only receives the pseudonym and what the receipt says. Cash payments count in sales but never create a customer profile.'**
  String get finterCustomersPrivacy;

  /// Accessible name of the segment chip group.
  ///
  /// In en, this message translates to:
  /// **'Segment'**
  String get finterCustomersSegmentGroup;

  /// Table header. Upper case.
  ///
  /// In en, this message translates to:
  /// **'ID'**
  String get finterCustomersColAlias;

  /// Table header. Upper case.
  ///
  /// In en, this message translates to:
  /// **'SEGMENT'**
  String get finterCustomersColSegment;

  /// Table header. Upper case.
  ///
  /// In en, this message translates to:
  /// **'VISITS'**
  String get finterCustomersColVisits;

  /// Table header. Upper case.
  ///
  /// In en, this message translates to:
  /// **'LAST SEEN'**
  String get finterCustomersColLastSeen;

  /// Table header. Upper case.
  ///
  /// In en, this message translates to:
  /// **'SPEND'**
  String get finterCustomersColSpend;

  /// Screen-reader label of a customer row.
  ///
  /// In en, this message translates to:
  /// **'{alias}, {segment}, {visits, plural, =1{1 visit} other{{visits} visits}}, last {last}'**
  String finterCustomersRowAria(
      String alias, String segment, int visits, String last);

  /// Line under the customer table.
  ///
  /// In en, this message translates to:
  /// **'Showing {shown} · {total} in total'**
  String finterCustomersShown(int shown, int total);

  /// Line under the table when the search hides every row.
  ///
  /// In en, this message translates to:
  /// **'No customer matches this search.'**
  String get finterCustomersNoMatch;

  /// Accessible name of the detail aside.
  ///
  /// In en, this message translates to:
  /// **'Customer details'**
  String get finterCustomersDetailLabel;

  /// Warning in the detail aside of an ambiguous card.
  ///
  /// In en, this message translates to:
  /// **'Two people may be sharing this card: there are two separate habits, morning and evening. No personal campaign is sent.'**
  String get finterCustomersShared;

  /// Detail label: days between visits.
  ///
  /// In en, this message translates to:
  /// **'Average interval'**
  String get finterCustomersAvgGap;

  /// Detail label.
  ///
  /// In en, this message translates to:
  /// **'Average basket'**
  String get finterCustomersAvgBasket;

  /// Average interval value.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 day} other{{count} days}}'**
  String finterCustomersGapDays(int count);

  /// Average interval of a one-visit customer.
  ///
  /// In en, this message translates to:
  /// **'single visit'**
  String get finterCustomersSingleVisit;

  /// Mono kicker over the hour strip. Upper case.
  ///
  /// In en, this message translates to:
  /// **'USUAL HOURS'**
  String get finterCustomersUsualHours;

  /// Screen-reader label of the hour strip; hours like 08:00, 09:00.
  ///
  /// In en, this message translates to:
  /// **'Visits most often at: {hours}'**
  String finterCustomersHoursAria(String hours);

  /// Screen-reader label of an empty hour strip.
  ///
  /// In en, this message translates to:
  /// **'No usual hours yet'**
  String get finterCustomersHoursNone;

  /// Mono kicker over the product chips. Upper case.
  ///
  /// In en, this message translates to:
  /// **'OFTEN BUYS'**
  String get finterCustomersFav;

  /// Detail CTA.
  ///
  /// In en, this message translates to:
  /// **'Go to campaigns'**
  String get finterCustomersCtaCampaigns;

  /// Detail CTA when a decision card waits for this customer.
  ///
  /// In en, this message translates to:
  /// **'See the card in Today'**
  String get finterCustomersCtaToday;

  /// Detail CTA.
  ///
  /// In en, this message translates to:
  /// **'Suggest a campaign'**
  String get finterCustomersCtaSuggest;

  /// Last seen today; time is HH:mm.
  ///
  /// In en, this message translates to:
  /// **'Today {time}'**
  String finterCustomersSeenToday(String time);

  /// Last seen yesterday.
  ///
  /// In en, this message translates to:
  /// **'Yesterday'**
  String get finterCustomersSeenYesterday;

  /// Last seen N days ago (N >= 2).
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 day ago} other{{count} days ago}}'**
  String finterCustomersSeenDaysAgo(int count);

  /// Day and month name of a first visit (14 June / 14 Haziran).
  ///
  /// In en, this message translates to:
  /// **'{date}'**
  String finterCustomersDate(DateTime date);

  /// A value the API did not send.
  ///
  /// In en, this message translates to:
  /// **'—'**
  String get finterCustomersUnknown;

  /// Campaigns header button.
  ///
  /// In en, this message translates to:
  /// **'Write your own campaign'**
  String get finterCampaignsNew;

  /// Accessible name of the campaign tab strip.
  ///
  /// In en, this message translates to:
  /// **'Campaign status'**
  String get finterCampaignsTabsLabel;

  /// Campaigns tab.
  ///
  /// In en, this message translates to:
  /// **'Live'**
  String get finterCampaignsTabLive;

  /// Campaigns tab.
  ///
  /// In en, this message translates to:
  /// **'Waiting'**
  String get finterCampaignsTabWaiting;

  /// Campaigns tab.
  ///
  /// In en, this message translates to:
  /// **'Finished'**
  String get finterCampaignsTabDone;

  /// Empty tab note.
  ///
  /// In en, this message translates to:
  /// **'No campaigns here yet.'**
  String get finterCampaignsEmpty;

  /// Accessible name of the detail aside.
  ///
  /// In en, this message translates to:
  /// **'Campaign details'**
  String get finterCampaignsDetailLabel;

  /// Detail fact label.
  ///
  /// In en, this message translates to:
  /// **'Type'**
  String get finterCampaignsFamily;

  /// Detail fact label.
  ///
  /// In en, this message translates to:
  /// **'Where'**
  String get finterCampaignsWhere;

  /// Progress row label.
  ///
  /// In en, this message translates to:
  /// **'Measurement'**
  String get finterCampaignsMeasure;

  /// Accessible name of the progress bar.
  ///
  /// In en, this message translates to:
  /// **'Measurement progress'**
  String get finterCampaignsProgress;

  /// Measured days out of 14.
  ///
  /// In en, this message translates to:
  /// **'{day} / 14 days'**
  String finterCampaignsDay(int day);

  /// Progress text of a campaign that has not started.
  ///
  /// In en, this message translates to:
  /// **'Not started'**
  String get finterCampaignsNotStarted;

  /// Campaign status label.
  ///
  /// In en, this message translates to:
  /// **'Live'**
  String get finterCampaignsStatusLive;

  /// Campaign status label.
  ///
  /// In en, this message translates to:
  /// **'Awaiting approval'**
  String get finterCampaignsStatusAwaiting;

  /// Campaign status label.
  ///
  /// In en, this message translates to:
  /// **'Queued'**
  String get finterCampaignsStatusQueued;

  /// Campaign status label.
  ///
  /// In en, this message translates to:
  /// **'Planned'**
  String get finterCampaignsStatusPlanned;

  /// Campaign status label.
  ///
  /// In en, this message translates to:
  /// **'Made permanent'**
  String get finterCampaignsStatusPermanent;

  /// Campaign status label.
  ///
  /// In en, this message translates to:
  /// **'Closed'**
  String get finterCampaignsStatusClosed;

  /// Campaign status label.
  ///
  /// In en, this message translates to:
  /// **'Paused'**
  String get finterCampaignsStatusPaused;

  /// Campaign detail action.
  ///
  /// In en, this message translates to:
  /// **'Pause'**
  String get finterCampaignsActPause;

  /// Campaign detail action.
  ///
  /// In en, this message translates to:
  /// **'Resume'**
  String get finterCampaignsActResume;

  /// Campaign detail action.
  ///
  /// In en, this message translates to:
  /// **'See at the till'**
  String get finterCampaignsActViewAtTill;

  /// Campaign detail action.
  ///
  /// In en, this message translates to:
  /// **'Decide in Today'**
  String get finterCampaignsActDecideToday;

  /// Campaign detail action.
  ///
  /// In en, this message translates to:
  /// **'Preview'**
  String get finterCampaignsActPreview;

  /// Campaign detail action.
  ///
  /// In en, this message translates to:
  /// **'Open the lesson note'**
  String get finterCampaignsActOpenLesson;

  /// Campaign detail action.
  ///
  /// In en, this message translates to:
  /// **'Try again'**
  String get finterCampaignsActRetry;

  /// Accessible name of the range switch.
  ///
  /// In en, this message translates to:
  /// **'Date range'**
  String get finterSalesRangeLabel;

  /// Accessible name of the KPI grid.
  ///
  /// In en, this message translates to:
  /// **'Summary'**
  String get finterSalesSummaryLabel;

  /// KPI label.
  ///
  /// In en, this message translates to:
  /// **'Revenue'**
  String get finterSalesKpiRevenue;

  /// KPI label.
  ///
  /// In en, this message translates to:
  /// **'Receipts'**
  String get finterSalesKpiReceipts;

  /// KPI label.
  ///
  /// In en, this message translates to:
  /// **'Average basket'**
  String get finterSalesKpiAvgBasket;

  /// KPI label.
  ///
  /// In en, this message translates to:
  /// **'Card share'**
  String get finterSalesKpiCardShare;

  /// One-day range text.
  ///
  /// In en, this message translates to:
  /// **'{month} {day}'**
  String finterSalesSpanDay(int day, String month);

  /// Range inside one month.
  ///
  /// In en, this message translates to:
  /// **'{month} {from}–{to}'**
  String finterSalesSpanSame(int from, int to, String month);

  /// Range across two months.
  ///
  /// In en, this message translates to:
  /// **'{fromMonth} {from} – {toMonth} {to}'**
  String finterSalesSpanCross(
      int from, String fromMonth, int to, String toMonth);

  /// Month name.
  ///
  /// In en, this message translates to:
  /// **'January'**
  String get finterSalesMonth1;

  /// Month name.
  ///
  /// In en, this message translates to:
  /// **'February'**
  String get finterSalesMonth2;

  /// Month name.
  ///
  /// In en, this message translates to:
  /// **'March'**
  String get finterSalesMonth3;

  /// Month name.
  ///
  /// In en, this message translates to:
  /// **'April'**
  String get finterSalesMonth4;

  /// Month name.
  ///
  /// In en, this message translates to:
  /// **'May'**
  String get finterSalesMonth5;

  /// Month name.
  ///
  /// In en, this message translates to:
  /// **'June'**
  String get finterSalesMonth6;

  /// Month name.
  ///
  /// In en, this message translates to:
  /// **'July'**
  String get finterSalesMonth7;

  /// Month name.
  ///
  /// In en, this message translates to:
  /// **'August'**
  String get finterSalesMonth8;

  /// Month name.
  ///
  /// In en, this message translates to:
  /// **'September'**
  String get finterSalesMonth9;

  /// Month name.
  ///
  /// In en, this message translates to:
  /// **'October'**
  String get finterSalesMonth10;

  /// Month name.
  ///
  /// In en, this message translates to:
  /// **'November'**
  String get finterSalesMonth11;

  /// Month name.
  ///
  /// In en, this message translates to:
  /// **'December'**
  String get finterSalesMonth12;

  /// Percentage.
  ///
  /// In en, this message translates to:
  /// **'{value}%'**
  String finterSalesPercent(int value);

  /// Cash total under the card share.
  ///
  /// In en, this message translates to:
  /// **'cash {amount}'**
  String finterSalesCashSub(String amount);

  /// Chart title.
  ///
  /// In en, this message translates to:
  /// **'Revenue by day'**
  String get finterSalesByDayTitle;

  /// Chart title.
  ///
  /// In en, this message translates to:
  /// **'Receipts by hour'**
  String get finterSalesByHourTitle;

  /// Mono kicker.
  ///
  /// In en, this message translates to:
  /// **'LAST 7 DAYS'**
  String get finterSalesKickerWeek;

  /// Mono kicker.
  ///
  /// In en, this message translates to:
  /// **'LAST 30 DAYS'**
  String get finterSalesKicker30;

  /// Mono kicker.
  ///
  /// In en, this message translates to:
  /// **'YESTERDAY'**
  String get finterSalesKickerDay;

  /// Weekday abbreviation.
  ///
  /// In en, this message translates to:
  /// **'Mon'**
  String get finterSalesDayMon;

  /// Weekday abbreviation.
  ///
  /// In en, this message translates to:
  /// **'Tue'**
  String get finterSalesDayTue;

  /// Weekday abbreviation.
  ///
  /// In en, this message translates to:
  /// **'Wed'**
  String get finterSalesDayWed;

  /// Weekday abbreviation.
  ///
  /// In en, this message translates to:
  /// **'Thu'**
  String get finterSalesDayThu;

  /// Weekday abbreviation.
  ///
  /// In en, this message translates to:
  /// **'Fri'**
  String get finterSalesDayFri;

  /// Weekday abbreviation.
  ///
  /// In en, this message translates to:
  /// **'Sat'**
  String get finterSalesDaySat;

  /// Weekday abbreviation.
  ///
  /// In en, this message translates to:
  /// **'Sun'**
  String get finterSalesDaySun;

  /// Day-bar value in thousands of lira.
  ///
  /// In en, this message translates to:
  /// **'₺{value}K'**
  String finterSalesBarValue(String value);

  /// Day chart summary.
  ///
  /// In en, this message translates to:
  /// **'Revenue for the last 7 days, in lira: {list}'**
  String finterSalesDaysAria(String list);

  /// Hour chart summary.
  ///
  /// In en, this message translates to:
  /// **'Receipts per hour. Busiest: {hour} with {count} receipts.'**
  String finterSalesHoursAria(String hour, int count);

  /// Hour bar tooltip.
  ///
  /// In en, this message translates to:
  /// **'{hour} · {count} receipts'**
  String finterSalesHourTip(String hour, int count);

  /// Hour chart legend.
  ///
  /// In en, this message translates to:
  /// **'Under P25, quiet slot'**
  String get finterSalesQuietLegend;

  /// Quiet slot note.
  ///
  /// In en, this message translates to:
  /// **'{from}–{to}: staff is in, the till is empty.'**
  String finterSalesQuietNote(String from, String to);

  /// Table column.
  ///
  /// In en, this message translates to:
  /// **'PRODUCT'**
  String get finterSalesColProduct;

  /// Table column.
  ///
  /// In en, this message translates to:
  /// **'DEPARTMENT'**
  String get finterSalesColDepartment;

  /// Table column.
  ///
  /// In en, this message translates to:
  /// **'QTY'**
  String get finterSalesColQty;

  /// Table column.
  ///
  /// In en, this message translates to:
  /// **'REVENUE'**
  String get finterSalesColRevenue;

  /// Devices header button; opens the pairing panel.
  ///
  /// In en, this message translates to:
  /// **'Pair new device'**
  String get finterDevicesPairAction;

  /// Title of the device pairing panel.
  ///
  /// In en, this message translates to:
  /// **'Open Finter on the device and enter this code'**
  String get finterDevicesPairTitle;

  /// Pairing step 1 (PWA, ADR-K05: no Android till app).
  ///
  /// In en, this message translates to:
  /// **'On the till tablet, open Finter Tail\'s till page in the browser and add it to the home screen.'**
  String get finterDevicesPairStep1;

  /// Pairing step 2.
  ///
  /// In en, this message translates to:
  /// **'Tap \"Pair this tablet\" and type the code.'**
  String get finterDevicesPairStep2;

  /// Pairing step 3.
  ///
  /// In en, this message translates to:
  /// **'Once the device shows up in this list, ring the first receipt.'**
  String get finterDevicesPairStep3;

  /// Caption under the pairing code.
  ///
  /// In en, this message translates to:
  /// **'Valid for {minutes} minutes'**
  String finterDevicesPairValid(int minutes);

  /// Accessible name of the device list.
  ///
  /// In en, this message translates to:
  /// **'Connected devices'**
  String get finterDevicesListLabel;

  /// Caption of the last-signal column of a device row.
  ///
  /// In en, this message translates to:
  /// **'Last signal'**
  String get finterDevicesLastSignal;

  /// Device connection status.
  ///
  /// In en, this message translates to:
  /// **'Connected'**
  String get finterDevicesConnected;

  /// Device connection status.
  ///
  /// In en, this message translates to:
  /// **'Offline'**
  String get finterDevicesOffline;

  /// Accessible name of a device row menu button.
  ///
  /// In en, this message translates to:
  /// **'{name} options'**
  String finterDevicesOptions(String name);

  /// Title of the cloud connection card (product name).
  ///
  /// In en, this message translates to:
  /// **'Hugin Cloud Link'**
  String get finterDevicesCloudTitle;

  /// Body of the cloud connection card.
  ///
  /// In en, this message translates to:
  /// **'Receipts arrive within a minute of being rung. If the link drops, past receipts stay but till cards stop.'**
  String get finterDevicesCloudBody;

  /// Cloud link status with the last sync time.
  ///
  /// In en, this message translates to:
  /// **'Connected · {time}'**
  String finterDevicesCloudStatus(String time);

  /// Cloud link button.
  ///
  /// In en, this message translates to:
  /// **'Resync'**
  String get finterDevicesResync;

  /// Businesses header button; opens the name field.
  ///
  /// In en, this message translates to:
  /// **'Add business'**
  String get finterBusinessesAdd;

  /// Business kind and branch count under the business name.
  ///
  /// In en, this message translates to:
  /// **'{kind} · {count, plural, =1{1 branch} other{{count} branches}}'**
  String finterBusinessesKindBranches(String kind, int count);

  /// Marks the branch every page is currently showing.
  ///
  /// In en, this message translates to:
  /// **'Open'**
  String get finterBusinessesOpen;

  /// Dashed tile at the end of a business card.
  ///
  /// In en, this message translates to:
  /// **'Add branch'**
  String get finterBusinessesAddBranch;

  /// Accessible name of the Settings tab strip.
  ///
  /// In en, this message translates to:
  /// **'Settings sections'**
  String get finterSettingsTabsLabel;

  /// Settings tab.
  ///
  /// In en, this message translates to:
  /// **'Privacy'**
  String get finterSettingsTabPrivacy;

  /// Settings form field.
  ///
  /// In en, this message translates to:
  /// **'Business type'**
  String get finterSettingsBusinessType;

  /// Help under the business day start field.
  ///
  /// In en, this message translates to:
  /// **'Receipts after midnight count toward the previous day.'**
  String get finterSettingsDayStartHelp;

  /// Settings form button.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get finterSettingsCancel;

  /// Settings form button.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get finterSettingsSave;

  /// Settings branches card button.
  ///
  /// In en, this message translates to:
  /// **'Add branch'**
  String get finterSettingsBranchAdd;

  /// Mono tag on the default branch.
  ///
  /// In en, this message translates to:
  /// **'DEFAULT'**
  String get finterSettingsBranchDefault;

  /// Settings team card button.
  ///
  /// In en, this message translates to:
  /// **'Invite to team'**
  String get finterSettingsMemberInvite;

  /// Branch access of a member who can open every branch.
  ///
  /// In en, this message translates to:
  /// **'All branches'**
  String get finterSettingsScopeAll;

  /// Privacy tab warning.
  ///
  /// In en, this message translates to:
  /// **'Personal campaigns (win-back, thank-you) stay off until the privacy notice is approved. Basket campaigns are not affected.'**
  String get finterSettingsPrivacyWarning;

  /// Privacy fact label.
  ///
  /// In en, this message translates to:
  /// **'Card number'**
  String get finterSettingsPrivacyCard;

  /// Privacy fact value.
  ///
  /// In en, this message translates to:
  /// **'Masked on the device, never reaches Finter'**
  String get finterSettingsPrivacyCardValue;

  /// Privacy fact label.
  ///
  /// In en, this message translates to:
  /// **'Customer identity'**
  String get finterSettingsPrivacyCustomer;

  /// Privacy fact value.
  ///
  /// In en, this message translates to:
  /// **'Pseudonymous ID only (#A7)'**
  String get finterSettingsPrivacyCustomerValue;

  /// Privacy fact label.
  ///
  /// In en, this message translates to:
  /// **'Data location'**
  String get finterSettingsPrivacyLocation;

  /// Privacy fact label.
  ///
  /// In en, this message translates to:
  /// **'Retention period'**
  String get finterSettingsPrivacyRetention;

  /// Title of the Finter Tail sign-in card.
  ///
  /// In en, this message translates to:
  /// **'Sign in to Finter Tail'**
  String get finterLoginTitle;

  /// Line under the Finter Tail sign-in title.
  ///
  /// In en, this message translates to:
  /// **'Use your email or Google. No wallet needed.'**
  String get finterLoginBody;

  /// Title of the Finter Tail sign-up card.
  ///
  /// In en, this message translates to:
  /// **'Create your Finter Tail account'**
  String get finterCreateTitle;

  /// Line under the Finter Tail sign-up title.
  ///
  /// In en, this message translates to:
  /// **'One account for your business.'**
  String get finterCreateBody;

  /// Collapsed section on the Finter Tail sign-in card that holds the wallet option.
  ///
  /// In en, this message translates to:
  /// **'Advanced'**
  String get finterAdvanced;

  /// Button in the Advanced section of the Finter Tail sign-in card.
  ///
  /// In en, this message translates to:
  /// **'Sign in with a wallet'**
  String get finterWalletSignIn;

  /// Title of the one-field step shown when an account has no name yet.
  ///
  /// In en, this message translates to:
  /// **'What should we call you?'**
  String get finterSetNameTitle;

  /// Explains why Finter Tail asks for a name.
  ///
  /// In en, this message translates to:
  /// **'Your name shows next to what you do in Finter Tail, such as approving a campaign.'**
  String get finterSetNameBody;

  /// Asks which register to pair a tablet with.
  ///
  /// In en, this message translates to:
  /// **'Which register is this tablet next to?'**
  String get finterDevicesPairFor;

  /// Empty register list.
  ///
  /// In en, this message translates to:
  /// **'No register has reported yet. Connect Hugin below; each register appears with its first receipt.'**
  String get finterDevicesNoRegisters;

  /// Register subtitle.
  ///
  /// In en, this message translates to:
  /// **'Hugin register · {serial}'**
  String finterDevicesRegisterKind(String serial);

  /// Branch column caption.
  ///
  /// In en, this message translates to:
  /// **'Branch'**
  String get finterDevicesBranch;

  /// A register discovered from a sale waits for a branch.
  ///
  /// In en, this message translates to:
  /// **'Choose a branch'**
  String get finterDevicesNeedsBranch;

  /// Branch picker title for a register.
  ///
  /// In en, this message translates to:
  /// **'Which branch is {name} in?'**
  String finterDevicesAssignBranch(String name);

  /// Tablet subtitle.
  ///
  /// In en, this message translates to:
  /// **'Till tablet · {register}'**
  String finterDevicesTabletKind(String register);

  /// Name of a tablet paired without one.
  ///
  /// In en, this message translates to:
  /// **'Till tablet'**
  String get finterDevicesTabletDefaultName;

  /// Removes a paired tablet.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get finterDevicesRemove;

  /// A removed tablet.
  ///
  /// In en, this message translates to:
  /// **'Removed'**
  String get finterDevicesRemoved;

  /// No signal yet.
  ///
  /// In en, this message translates to:
  /// **'Not yet'**
  String get finterDevicesNever;

  /// No Hugin link yet.
  ///
  /// In en, this message translates to:
  /// **'Not connected'**
  String get finterDevicesCloudNotConnected;

  /// Creates the Hugin link and its key.
  ///
  /// In en, this message translates to:
  /// **'Connect Hugin'**
  String get finterDevicesCloudConnect;

  /// Link created, nothing received yet.
  ///
  /// In en, this message translates to:
  /// **'Waiting for the first receipt'**
  String get finterDevicesCloudPending;

  /// The link stopped authenticating.
  ///
  /// In en, this message translates to:
  /// **'Needs a new key'**
  String get finterDevicesCloudNeedsReauth;

  /// Issues a new device key.
  ///
  /// In en, this message translates to:
  /// **'New key'**
  String get finterDevicesCloudRotate;

  /// Issued key panel title.
  ///
  /// In en, this message translates to:
  /// **'Type these into the Hugin panel'**
  String get finterDevicesKeyTitle;

  /// Receiver address caption.
  ///
  /// In en, this message translates to:
  /// **'Address'**
  String get finterDevicesKeyEndpoint;

  /// Device key caption.
  ///
  /// In en, this message translates to:
  /// **'Key (X-ApiKey)'**
  String get finterDevicesKeyKey;

  /// Warns that the key is shown once.
  ///
  /// In en, this message translates to:
  /// **'The key is shown only now. If it is lost, make a new one.'**
  String get finterDevicesKeyOnce;

  /// Last finished import.
  ///
  /// In en, this message translates to:
  /// **'Last import: {seen} receipts, {created} new'**
  String finterDevicesLastImport(int seen, int created);

  /// An import in progress.
  ///
  /// In en, this message translates to:
  /// **'Importing… {seen} receipts so far'**
  String finterDevicesImporting(int seen);

  /// Receipts pushed today.
  ///
  /// In en, this message translates to:
  /// **'Today: {count} receipts'**
  String finterDevicesTodayPushes(int count);

  /// Campaign family name (server family id).
  ///
  /// In en, this message translates to:
  /// **'{family, select, win_back{Win back} second_visit{Second visit} vip_thanks{Thank-you} quiet_hour{Quiet hour} second_item{Second item} slow_product{Slow product} bundle{Bundle} habit_shift{Habit shift} early_leave{Early leave} order_cut{Order cut} other{Campaign}}'**
  String finterFamily(String family);

  /// Where a campaign reaches the customer.
  ///
  /// In en, this message translates to:
  /// **'{channel, select, sms{SMS} wa{WhatsApp} other{At the till}}'**
  String finterChannel(String channel);

  /// Kicker of a card's expected effect.
  ///
  /// In en, this message translates to:
  /// **'EXPECTED'**
  String get finterTodayImpact;

  /// Expected effect amount.
  ///
  /// In en, this message translates to:
  /// **'≈ {amount}'**
  String finterTodayImpactValue(String amount);

  /// Result of approving a till card.
  ///
  /// In en, this message translates to:
  /// **'Approved. The cashier sees it on the till card.'**
  String get finterTodayApprovedTill;

  /// Result of approving a remote (SMS) card.
  ///
  /// In en, this message translates to:
  /// **'Approved. The message goes out only if consent and İYS allow it.'**
  String get finterTodayApprovedRemote;

  /// The single-use coupon code shown once after approval.
  ///
  /// In en, this message translates to:
  /// **'Coupon code: {code}'**
  String finterTodayCouponCode(String code);

  /// 409 RECOMMENDATION_STALE.
  ///
  /// In en, this message translates to:
  /// **'Someone decided this card first. The list was refreshed.'**
  String get finterTodayStale;

  /// A decide call failed.
  ///
  /// In en, this message translates to:
  /// **'The decision was not saved. Try again.'**
  String get finterTodayDecideFailed;

  /// No open recommendations.
  ///
  /// In en, this message translates to:
  /// **'No decision is waiting. The agent prepares cards on its morning round.'**
  String get finterTodayNoDecisions;

  /// Opens a card's evidence.
  ///
  /// In en, this message translates to:
  /// **'Why?'**
  String get finterTodayWhy;

  /// Closes a card's evidence.
  ///
  /// In en, this message translates to:
  /// **'Hide'**
  String get finterTodayHideWhy;

  /// Kicker of the impact formula.
  ///
  /// In en, this message translates to:
  /// **'CALCULATION'**
  String get finterTodayFormula;

  /// A card written by the agent.
  ///
  /// In en, this message translates to:
  /// **'Agent'**
  String get finterTodayFromAgent;

  /// A card from the rules (no model).
  ///
  /// In en, this message translates to:
  /// **'Rule'**
  String get finterTodayFromRule;

  /// No active campaigns.
  ///
  /// In en, this message translates to:
  /// **'No campaign is running.'**
  String get finterTodayNoRunning;

  /// No agent review runs.
  ///
  /// In en, this message translates to:
  /// **'No round yet. The first one runs tomorrow morning.'**
  String get finterTodayNoRound;

  /// A successful review run.
  ///
  /// In en, this message translates to:
  /// **'Round finished; the cards passed the checks.'**
  String get finterTodayRoundOk;

  /// A failed review run (rule text fallback).
  ///
  /// In en, this message translates to:
  /// **'The model did not answer; the cards came from the rules.'**
  String get finterTodayRoundFailed;

  /// Stops a running campaign.
  ///
  /// In en, this message translates to:
  /// **'Stop'**
  String get finterCampaignsActStop;

  /// A stopped campaign.
  ///
  /// In en, this message translates to:
  /// **'Stopped'**
  String get finterCampaignsStopped;

  /// A campaign past its end date.
  ///
  /// In en, this message translates to:
  /// **'Ended'**
  String get finterCampaignsEnded;

  /// Fact label.
  ///
  /// In en, this message translates to:
  /// **'Coupons used'**
  String get finterCampaignsRedeemed;

  /// Fact label: treated return rate.
  ///
  /// In en, this message translates to:
  /// **'Came back'**
  String get finterCampaignsReturn;

  /// Return rate vs control.
  ///
  /// In en, this message translates to:
  /// **'{treated}% (control {control}%)'**
  String finterCampaignsReturnValue(int treated, int control);

  /// Measurement too small.
  ///
  /// In en, this message translates to:
  /// **'Not enough customers yet ({treated} vs {control}); the result means something from 20 on each side.'**
  String finterCampaignsInsufficient(int treated, int control);

  /// Measured lift.
  ///
  /// In en, this message translates to:
  /// **'{points} points more than the control group (range {low} to {high}); extra revenue {extra}.'**
  String finterCampaignsLift(
      String points, String low, String high, String extra);

  /// Remote campaign message counts.
  ///
  /// In en, this message translates to:
  /// **'{sent} messages sent, {blocked} blocked (no consent, İYS or quota).'**
  String finterCampaignsMessages(int sent, int blocked);

  /// A recommendation not decided yet.
  ///
  /// In en, this message translates to:
  /// **'Waiting for your decision in Today.'**
  String get finterCampaignsWaitingRule;

  /// Stop failed.
  ///
  /// In en, this message translates to:
  /// **'The campaign could not be stopped. Try again.'**
  String get finterCampaignsStopFailed;

  /// Till screen lede.
  ///
  /// In en, this message translates to:
  /// **'What the till tablet shows: one card at a time, customers only by alias. Approve or skip it at the register.'**
  String get finterTillLedeReal;

  /// No open till cards.
  ///
  /// In en, this message translates to:
  /// **'No card is waiting for the till.'**
  String get finterTillNoCards;

  /// Hint to pair a tablet.
  ///
  /// In en, this message translates to:
  /// **'Pair a tablet in Devices; the cards appear on it.'**
  String get finterTillPairHint;

  /// Link to Devices.
  ///
  /// In en, this message translates to:
  /// **'Open devices'**
  String get finterTillOpenDevices;

  /// Approves the till card.
  ///
  /// In en, this message translates to:
  /// **'Approve'**
  String get finterTillApprove;

  /// Title above the big code after approval.
  ///
  /// In en, this message translates to:
  /// **'Coupon code'**
  String get finterTillCouponTitle;

  /// Under the code.
  ///
  /// In en, this message translates to:
  /// **'Give it to {alias}; it works once.'**
  String finterTillCouponHint(String alias);

  /// A till card without a coupon was approved.
  ///
  /// In en, this message translates to:
  /// **'Approved.'**
  String get finterTillApplied;

  /// Card skipped.
  ///
  /// In en, this message translates to:
  /// **'Skipped. The next card comes in a moment.'**
  String get finterTillSkipped;

  /// Loads the next card.
  ///
  /// In en, this message translates to:
  /// **'Next card'**
  String get finterTillNext;

  /// Today list title.
  ///
  /// In en, this message translates to:
  /// **'If they come today'**
  String get finterTillTodayTitle;

  /// Empty today list.
  ///
  /// In en, this message translates to:
  /// **'No open coupon.'**
  String get finterTillTodayEmpty;

  /// The customer paid by card today.
  ///
  /// In en, this message translates to:
  /// **'Here today'**
  String get finterTillArrived;

  /// Redeems a coupon from the list.
  ///
  /// In en, this message translates to:
  /// **'Apply'**
  String get finterTillApply;

  /// Code entry title.
  ///
  /// In en, this message translates to:
  /// **'Customer shows a code'**
  String get finterTillRedeemTitle;

  /// Code field label.
  ///
  /// In en, this message translates to:
  /// **'Coupon code (6 characters)'**
  String get finterTillRedeemField;

  /// Redeems a typed code.
  ///
  /// In en, this message translates to:
  /// **'Redeem'**
  String get finterTillRedeem;

  /// Redeem success.
  ///
  /// In en, this message translates to:
  /// **'Coupon used. Give the discount at the register.'**
  String get finterTillRedeemed;

  /// COUPON_USED.
  ///
  /// In en, this message translates to:
  /// **'This coupon was already used.'**
  String get finterTillCouponUsed;

  /// COUPON_INVALID.
  ///
  /// In en, this message translates to:
  /// **'No such coupon.'**
  String get finterTillCouponInvalid;

  /// Generic till failure.
  ///
  /// In en, this message translates to:
  /// **'That did not go through. Try again.'**
  String get finterTillFailed;

  /// Pairing screen title.
  ///
  /// In en, this message translates to:
  /// **'Pair this tablet'**
  String get finterTillPairTitle;

  /// Pairing instructions.
  ///
  /// In en, this message translates to:
  /// **'In Finter Tail, open Devices, pick this register and type the six-digit code here.'**
  String get finterTillPairBody;

  /// Pairing code field.
  ///
  /// In en, this message translates to:
  /// **'Pairing code'**
  String get finterTillPairField;

  /// Pairs the tablet.
  ///
  /// In en, this message translates to:
  /// **'Pair'**
  String get finterTillPairAction;

  /// Pairing failed.
  ///
  /// In en, this message translates to:
  /// **'The code did not work. Ask for a new one.'**
  String get finterTillPairFailed;

  /// Forgets the device token.
  ///
  /// In en, this message translates to:
  /// **'Unpair'**
  String get finterTillUnpair;

  /// Device token revoked (401).
  ///
  /// In en, this message translates to:
  /// **'This tablet was removed. Pair it again.'**
  String get finterTillUnpaired;

  /// Segment: overdue by 1.5× the personal interval.
  ///
  /// In en, this message translates to:
  /// **'At risk'**
  String get finterSegmentAtRisk;

  /// Segment: comes back, over a month apart.
  ///
  /// In en, this message translates to:
  /// **'Occasional'**
  String get finterSegmentOccasional;

  /// Kicker of the consent block.
  ///
  /// In en, this message translates to:
  /// **'CONSENT'**
  String get finterCustomersConsents;

  /// Consent purpose.
  ///
  /// In en, this message translates to:
  /// **'{purpose, select, profiling{Profile and offers} marketing_sms{SMS messages} marketing_wa{WhatsApp messages} other{{purpose}}}'**
  String finterConsentPurpose(String purpose);

  /// Consent state.
  ///
  /// In en, this message translates to:
  /// **'{state, select, granted{Given} withdrawn{Withdrawn} other{None}}'**
  String finterConsentState(String state);

  /// Kicker of the activity list.
  ///
  /// In en, this message translates to:
  /// **'TIMELINE'**
  String get finterCustomersTimeline;

  /// Empty timeline.
  ///
  /// In en, this message translates to:
  /// **'Nothing yet.'**
  String get finterCustomersTimelineEmpty;

  /// Timeline line kind.
  ///
  /// In en, this message translates to:
  /// **'{kind, select, note{Note} campaign{Campaign} coupon_used{Coupon used} consent{Consent} other{{kind}}}'**
  String finterActivityKind(String kind);

  /// Note field label.
  ///
  /// In en, this message translates to:
  /// **'Add a note (no names or phone numbers)'**
  String get finterCustomersNoteField;

  /// Saves a note.
  ///
  /// In en, this message translates to:
  /// **'Add note'**
  String get finterCustomersNoteAdd;

  /// Note save failed.
  ///
  /// In en, this message translates to:
  /// **'The note was not saved.'**
  String get finterCustomersNoteFailed;

  /// Starts the forget flow.
  ///
  /// In en, this message translates to:
  /// **'Forget this customer (KVKK)'**
  String get finterCustomersForget;

  /// Forget confirmation.
  ///
  /// In en, this message translates to:
  /// **'{alias}\'s profile, consents and notes are deleted for good. Receipts stay without a customer. Continue?'**
  String finterCustomersForgetConfirm(String alias);

  /// Confirms forgetting.
  ///
  /// In en, this message translates to:
  /// **'Yes, forget'**
  String get finterCustomersForgetYes;

  /// Forget 403.
  ///
  /// In en, this message translates to:
  /// **'Only the business owner can do this.'**
  String get finterCustomersForgetOwnerOnly;

  /// Forget failed.
  ///
  /// In en, this message translates to:
  /// **'The customer was not forgotten. Try again.'**
  String get finterCustomersForgetFailed;

  /// Placeholder while the agent answers.
  ///
  /// In en, this message translates to:
  /// **'Looking at the receipts…'**
  String get finterAgentThinking;

  /// Chat failed.
  ///
  /// In en, this message translates to:
  /// **'I could not answer that. Try again in a moment.'**
  String get finterAgentFailed;

  /// AGENT_BUDGET_EXCEEDED.
  ///
  /// In en, this message translates to:
  /// **'This month\'s agent budget is used up. Raise it in Rules or wait for next month.'**
  String get finterAgentBudgetReached;

  /// AGENT_UNAVAILABLE.
  ///
  /// In en, this message translates to:
  /// **'No model is set up for the agent yet; the cards still come from the rules.'**
  String get finterAgentNoModel;

  /// Empty conversation.
  ///
  /// In en, this message translates to:
  /// **'Ask about your sales or customers. The agent sees only totals and aliases, never names or card numbers.'**
  String get finterAgentEmptyChat;

  /// Tools the agent called.
  ///
  /// In en, this message translates to:
  /// **'Looked at: {tools}'**
  String finterAgentUsedTools(String tools);

  /// Suggested question.
  ///
  /// In en, this message translates to:
  /// **'List the customers who stopped coming'**
  String get finterAgentAskLapsing;

  /// Suggested question.
  ///
  /// In en, this message translates to:
  /// **'What did I sell little of this week?'**
  String get finterAgentAskSlow;

  /// Suggested question.
  ///
  /// In en, this message translates to:
  /// **'What would you suggest for Saturday?'**
  String get finterAgentAskSaturday;

  /// Saves the agent rules.
  ///
  /// In en, this message translates to:
  /// **'Save rules'**
  String get finterAgentRulesSave;

  /// Rules saved.
  ///
  /// In en, this message translates to:
  /// **'Saved.'**
  String get finterAgentRulesSaved;

  /// Rules save failed.
  ///
  /// In en, this message translates to:
  /// **'The rules were not saved. Try again.'**
  String get finterAgentRulesSaveFailed;

  /// Rules 403.
  ///
  /// In en, this message translates to:
  /// **'Only the business owner can change the rules.'**
  String get finterAgentRulesOwnerOnly;

  /// No finished campaigns.
  ///
  /// In en, this message translates to:
  /// **'No campaign has finished yet. Notes appear after the 14-day measurement.'**
  String get finterAgentNotesEmpty;

  /// Lift above zero with confidence.
  ///
  /// In en, this message translates to:
  /// **'Worked'**
  String get finterAgentNoteWorked;

  /// Not enough customers to say.
  ///
  /// In en, this message translates to:
  /// **'Too few'**
  String get finterAgentNoteInsufficient;

  /// The range spans zero.
  ///
  /// In en, this message translates to:
  /// **'Unclear'**
  String get finterAgentNoteUnclear;

  /// Heat map title.
  ///
  /// In en, this message translates to:
  /// **'Day × hour'**
  String get finterSalesHeatmapTitle;

  /// Heat map range.
  ///
  /// In en, this message translates to:
  /// **'LAST {weeks} WEEKS'**
  String finterSalesHeatmapWeeks(int weeks);

  /// Heat map screen-reader label.
  ///
  /// In en, this message translates to:
  /// **'Receipts per weekday and hour; darker is busier.'**
  String get finterSalesHeatmapAria;

  /// Z table title.
  ///
  /// In en, this message translates to:
  /// **'End of day (Z)'**
  String get finterSalesZTitle;

  /// Z table kicker.
  ///
  /// In en, this message translates to:
  /// **'OVER 0.5% = MISSING RECEIPTS'**
  String get finterSalesZHint;

  /// Empty Z table.
  ///
  /// In en, this message translates to:
  /// **'No Z report has arrived yet.'**
  String get finterSalesZEmpty;

  /// Z column.
  ///
  /// In en, this message translates to:
  /// **'Day'**
  String get finterSalesZDate;

  /// Z column.
  ///
  /// In en, this message translates to:
  /// **'Z no.'**
  String get finterSalesZNo;

  /// Z column.
  ///
  /// In en, this message translates to:
  /// **'Z total'**
  String get finterSalesZTotal;

  /// Z column.
  ///
  /// In en, this message translates to:
  /// **'Finter got'**
  String get finterSalesZReceived;

  /// Z column.
  ///
  /// In en, this message translates to:
  /// **'Gap'**
  String get finterSalesZDrift;

  /// Drift percent.
  ///
  /// In en, this message translates to:
  /// **'{value}%'**
  String finterSalesZDriftValue(String value);

  /// Sidebar till card before any register reported.
  ///
  /// In en, this message translates to:
  /// **'Till'**
  String get finterShellNoTillName;

  /// Settings tab.
  ///
  /// In en, this message translates to:
  /// **'Shifts & waste'**
  String get finterSettingsTabStaff;

  /// Settings saved.
  ///
  /// In en, this message translates to:
  /// **'Saved.'**
  String get finterSettingsSaved;

  /// Settings save failed.
  ///
  /// In en, this message translates to:
  /// **'Not saved. Try again.'**
  String get finterSettingsSaveFailed;

  /// New branch field.
  ///
  /// In en, this message translates to:
  /// **'Branch name'**
  String get finterSettingsBranchName;

  /// Invite role select.
  ///
  /// In en, this message translates to:
  /// **'Role'**
  String get finterSettingsInviteRole;

  /// Shown with a new invite code.
  ///
  /// In en, this message translates to:
  /// **'Send this code to the person; they type it under \"I have an invitation code\" after signing in. It works once.'**
  String get finterSettingsInviteCode;

  /// Server location is an open legal item.
  ///
  /// In en, this message translates to:
  /// **'Decided before the pilot (legal package)'**
  String get finterSettingsPrivacyLocationValue;

  /// Retention facts.
  ///
  /// In en, this message translates to:
  /// **'Raw pushes 30 days; a deleted business is erased 30 days later'**
  String get finterSettingsPrivacyRetentionValue;

  /// Consent QR link title.
  ///
  /// In en, this message translates to:
  /// **'Table card link'**
  String get finterSettingsConsentLinkTitle;

  /// Consent link explanation.
  ///
  /// In en, this message translates to:
  /// **'Print it as a QR on the table card: customers give consent there with their receipt (last 4 digits and amount).'**
  String get finterSettingsConsentLinkBody;

  /// Export title.
  ///
  /// In en, this message translates to:
  /// **'Export data'**
  String get finterSettingsExportTitle;

  /// Export explanation.
  ///
  /// In en, this message translates to:
  /// **'A ZIP of CSV files: branches, products, receipts, customers by alias, campaigns, coupons, consents. No phone numbers, card digits or coupon codes.'**
  String get finterSettingsExportBody;

  /// Export button.
  ///
  /// In en, this message translates to:
  /// **'Download ZIP'**
  String get finterSettingsExport;

  /// Export failed.
  ///
  /// In en, this message translates to:
  /// **'The export failed. Try again.'**
  String get finterSettingsExportFailed;

  /// Staff tab intro.
  ///
  /// In en, this message translates to:
  /// **'Shifts let the agent suggest an early leave in quiet hours; waste lets it suggest baking less.'**
  String get finterSettingsStaffBody;

  /// Shift form title.
  ///
  /// In en, this message translates to:
  /// **'Today\'s shift'**
  String get finterSettingsShiftTitle;

  /// Shift start.
  ///
  /// In en, this message translates to:
  /// **'Starts (HH:mm)'**
  String get finterSettingsShiftStart;

  /// Shift end.
  ///
  /// In en, this message translates to:
  /// **'Ends (HH:mm)'**
  String get finterSettingsShiftEnd;

  /// Shift staff count.
  ///
  /// In en, this message translates to:
  /// **'People'**
  String get finterSettingsShiftStaff;

  /// Saves a shift.
  ///
  /// In en, this message translates to:
  /// **'Add shift'**
  String get finterSettingsShiftAdd;

  /// Waste form title.
  ///
  /// In en, this message translates to:
  /// **'Today\'s waste'**
  String get finterSettingsWasteTitle;

  /// Waste product.
  ///
  /// In en, this message translates to:
  /// **'Product'**
  String get finterSettingsWasteProduct;

  /// Waste quantity.
  ///
  /// In en, this message translates to:
  /// **'Pieces'**
  String get finterSettingsWasteQty;

  /// Waste cost.
  ///
  /// In en, this message translates to:
  /// **'Cost (₺)'**
  String get finterSettingsWasteCost;

  /// Saves waste.
  ///
  /// In en, this message translates to:
  /// **'Add waste'**
  String get finterSettingsWasteAdd;

  /// Shift/waste validation.
  ///
  /// In en, this message translates to:
  /// **'Check the values (times as HH:mm, numbers only).'**
  String get finterSettingsStaffInvalid;

  /// Join with an invite.
  ///
  /// In en, this message translates to:
  /// **'I have an invitation code'**
  String get finterInviteJoinTitle;

  /// Invite code field.
  ///
  /// In en, this message translates to:
  /// **'Invitation code'**
  String get finterInviteJoinField;

  /// Accepts the invite.
  ///
  /// In en, this message translates to:
  /// **'Join'**
  String get finterInviteJoin;

  /// Invite accept failed.
  ///
  /// In en, this message translates to:
  /// **'The code did not work. Ask for a new one.'**
  String get finterInviteJoinFailed;

  /// Branch count under a business.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 branch} other{{count} branches}}'**
  String finterBusinessesBranchCount(int count);

  /// Registers on a branch.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =0{No register yet} =1{1 register} other{{count} registers}}'**
  String finterBusinessesRegisters(int count);

  /// Branch has registers.
  ///
  /// In en, this message translates to:
  /// **'Registers connected'**
  String get finterBusinessesRegistersOn;

  /// Branch has no register.
  ///
  /// In en, this message translates to:
  /// **'Waiting for setup'**
  String get finterBusinessesRegistersWaiting;

  /// Consent page intro.
  ///
  /// In en, this message translates to:
  /// **'{business} would like to remember your visits by your card and send you offers. You choose each one; you can take it back any time on this page.'**
  String finterConsentIntro(String business);

  /// Profiling purpose.
  ///
  /// In en, this message translates to:
  /// **'Remember my visits and suggest offers at the till'**
  String get finterConsentProfiling;

  /// SMS purpose.
  ///
  /// In en, this message translates to:
  /// **'Send me offers by SMS (at most 2 a month)'**
  String get finterConsentSms;

  /// Phone field.
  ///
  /// In en, this message translates to:
  /// **'Mobile phone'**
  String get finterConsentPhone;

  /// Card ending field.
  ///
  /// In en, this message translates to:
  /// **'Last 4 digits of the card you paid with'**
  String get finterConsentLast4;

  /// Receipt amount field.
  ///
  /// In en, this message translates to:
  /// **'Amount on the receipt (₺)'**
  String get finterConsentAmount;

  /// Starts the SMS code step.
  ///
  /// In en, this message translates to:
  /// **'Send me a code'**
  String get finterConsentSend;

  /// Form validation.
  ///
  /// In en, this message translates to:
  /// **'Pick at least one option and fill in the card ending and the amount.'**
  String get finterConsentCheckForm;

  /// Receipt did not match.
  ///
  /// In en, this message translates to:
  /// **'We could not find that receipt in the last few hours. Check the card ending and the amount.'**
  String get finterConsentNoMatch;

  /// Code sent.
  ///
  /// In en, this message translates to:
  /// **'We sent a six-digit code to your phone.'**
  String get finterConsentCodeSent;

  /// OTP field.
  ///
  /// In en, this message translates to:
  /// **'Code'**
  String get finterConsentCodeField;

  /// Confirms the code.
  ///
  /// In en, this message translates to:
  /// **'Confirm'**
  String get finterConsentConfirm;

  /// OTP failed.
  ///
  /// In en, this message translates to:
  /// **'The code is wrong or expired.'**
  String get finterConsentWrongCode;

  /// Consent saved.
  ///
  /// In en, this message translates to:
  /// **'Thank you, saved. You can take it back any time on this page.'**
  String get finterConsentDone;

  /// Opens withdrawal.
  ///
  /// In en, this message translates to:
  /// **'Take back my consent'**
  String get finterConsentWithdrawLink;

  /// Withdrawal intro.
  ///
  /// In en, this message translates to:
  /// **'Type the phone you gave; we send a code to confirm.'**
  String get finterConsentWithdrawIntro;

  /// Withdrawal done.
  ///
  /// In en, this message translates to:
  /// **'Done. You will get no more offers from this business.'**
  String get finterConsentWithdrawn;

  /// Generic consent failure.
  ///
  /// In en, this message translates to:
  /// **'That did not go through. Try again.'**
  String get finterConsentFailed;

  /// 429 on the consent page.
  ///
  /// In en, this message translates to:
  /// **'Too many tries. Wait a little and try again.'**
  String get finterConsentTooMany;

  /// Unknown short code.
  ///
  /// In en, this message translates to:
  /// **'This link does not work. Scan the QR on the table card again.'**
  String get finterConsentLinkInvalid;

  /// Text version footer.
  ///
  /// In en, this message translates to:
  /// **'Consent text version {version}'**
  String finterConsentTextVersion(String version);

  /// No description provided for @widgetGalleryTitle.
  ///
  /// In en, this message translates to:
  /// **'Widget gallery'**
  String get widgetGalleryTitle;

  /// No description provided for @widgetGalleryDescription.
  ///
  /// In en, this message translates to:
  /// **'Compare layouts, section tabs and page states.'**
  String get widgetGalleryDescription;

  /// No description provided for @widgetGalleryList.
  ///
  /// In en, this message translates to:
  /// **'List and discovery'**
  String get widgetGalleryList;

  /// No description provided for @widgetGalleryDetail.
  ///
  /// In en, this message translates to:
  /// **'Details'**
  String get widgetGalleryDetail;

  /// No description provided for @widgetGalleryChat.
  ///
  /// In en, this message translates to:
  /// **'Chat'**
  String get widgetGalleryChat;

  /// No description provided for @widgetGalleryForm.
  ///
  /// In en, this message translates to:
  /// **'Form and settings'**
  String get widgetGalleryForm;

  /// No description provided for @widgetGalleryTool.
  ///
  /// In en, this message translates to:
  /// **'Full-screen tool'**
  String get widgetGalleryTool;

  /// No description provided for @widgetGalleryTheme.
  ///
  /// In en, this message translates to:
  /// **'Theme'**
  String get widgetGalleryTheme;

  /// No description provided for @widgetGalleryBone.
  ///
  /// In en, this message translates to:
  /// **'Bone'**
  String get widgetGalleryBone;

  /// No description provided for @widgetGalleryWidth.
  ///
  /// In en, this message translates to:
  /// **'Preview width'**
  String get widgetGalleryWidth;

  /// No description provided for @widgetGalleryText.
  ///
  /// In en, this message translates to:
  /// **'Text size'**
  String get widgetGalleryText;

  /// No description provided for @widgetGalleryState.
  ///
  /// In en, this message translates to:
  /// **'Page state'**
  String get widgetGalleryState;

  /// No description provided for @widgetGalleryReady.
  ///
  /// In en, this message translates to:
  /// **'Content'**
  String get widgetGalleryReady;

  /// No description provided for @widgetGalleryLoading.
  ///
  /// In en, this message translates to:
  /// **'Loading'**
  String get widgetGalleryLoading;

  /// No description provided for @widgetGalleryEmpty.
  ///
  /// In en, this message translates to:
  /// **'No results'**
  String get widgetGalleryEmpty;

  /// No description provided for @widgetGalleryError.
  ///
  /// In en, this message translates to:
  /// **'Could not load the page'**
  String get widgetGalleryError;

  /// No description provided for @widgetGalleryOffline.
  ///
  /// In en, this message translates to:
  /// **'You are offline'**
  String get widgetGalleryOffline;

  /// No description provided for @widgetGallerySignIn.
  ///
  /// In en, this message translates to:
  /// **'Sign in to continue'**
  String get widgetGallerySignIn;

  /// No description provided for @widgetGalleryForbidden.
  ///
  /// In en, this message translates to:
  /// **'You do not have access'**
  String get widgetGalleryForbidden;

  /// No description provided for @widgetGalleryName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get widgetGalleryName;

  /// No description provided for @widgetGalleryChatIntro.
  ///
  /// In en, this message translates to:
  /// **'What can I help you with?'**
  String get widgetGalleryChatIntro;

  /// No description provided for @widgetGalleryMessage.
  ///
  /// In en, this message translates to:
  /// **'Write a message'**
  String get widgetGalleryMessage;

  /// No description provided for @widgetGallerySend.
  ///
  /// In en, this message translates to:
  /// **'Send'**
  String get widgetGallerySend;

  /// No description provided for @widgetGalleryAll.
  ///
  /// In en, this message translates to:
  /// **'All agents'**
  String get widgetGalleryAll;

  /// No description provided for @widgetGallerySaved.
  ///
  /// In en, this message translates to:
  /// **'Saved'**
  String get widgetGallerySaved;

  /// No description provided for @widgetGallerySearch.
  ///
  /// In en, this message translates to:
  /// **'Search agents'**
  String get widgetGallerySearch;

  /// No description provided for @widgetGalleryResults.
  ///
  /// In en, this message translates to:
  /// **'Agents'**
  String get widgetGalleryResults;

  /// No description provided for @widgetGallerySegmentExample.
  ///
  /// In en, this message translates to:
  /// **'Settings selector'**
  String get widgetGallerySegmentExample;

  /// No description provided for @widgetGalleryFit.
  ///
  /// In en, this message translates to:
  /// **'Fit screen'**
  String get widgetGalleryFit;

  /// No description provided for @finterSetupProgress.
  ///
  /// In en, this message translates to:
  /// **'Setup progress'**
  String get finterSetupProgress;

  /// No description provided for @finterSetupFirstCampaign.
  ///
  /// In en, this message translates to:
  /// **'Approve the first campaign'**
  String get finterSetupFirstCampaign;

  /// No description provided for @finterSetupFinished.
  ///
  /// In en, this message translates to:
  /// **'Setup complete'**
  String get finterSetupFinished;

  /// No description provided for @settingsRolesTab.
  ///
  /// In en, this message translates to:
  /// **'Roles'**
  String get settingsRolesTab;

  /// No description provided for @settingsRolesBlurb.
  ///
  /// In en, this message translates to:
  /// **'Admins manage the platform settings on this page; operators approve Embassy links and jobs. Wallets in ADMIN_WALLETS are always admins and are changed on the server.'**
  String get settingsRolesBlurb;

  /// No description provided for @settingsRolesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No roles granted yet.'**
  String get settingsRolesEmpty;

  /// No description provided for @settingsRolesFromEnv.
  ///
  /// In en, this message translates to:
  /// **'ADMIN_WALLETS'**
  String get settingsRolesFromEnv;

  /// No description provided for @settingsRolesGrantedBy.
  ///
  /// In en, this message translates to:
  /// **'granted by {wallet}'**
  String settingsRolesGrantedBy(String wallet);

  /// No description provided for @settingsRolesWallet.
  ///
  /// In en, this message translates to:
  /// **'Wallet address'**
  String get settingsRolesWallet;

  /// No description provided for @settingsRolesRole.
  ///
  /// In en, this message translates to:
  /// **'Role'**
  String get settingsRolesRole;

  /// No description provided for @settingsRolesAdmin.
  ///
  /// In en, this message translates to:
  /// **'Admin'**
  String get settingsRolesAdmin;

  /// No description provided for @settingsRolesOperator.
  ///
  /// In en, this message translates to:
  /// **'Operator'**
  String get settingsRolesOperator;

  /// No description provided for @settingsRolesGrant.
  ///
  /// In en, this message translates to:
  /// **'Grant role'**
  String get settingsRolesGrant;

  /// No description provided for @settingsRolesGranted.
  ///
  /// In en, this message translates to:
  /// **'Role granted'**
  String get settingsRolesGranted;

  /// No description provided for @settingsRolesRevokeTitle.
  ///
  /// In en, this message translates to:
  /// **'Remove this role?'**
  String get settingsRolesRevokeTitle;

  /// No description provided for @settingsRolesRevokeBody.
  ///
  /// In en, this message translates to:
  /// **'{wallet} loses the {role} role. Other servers apply it within 30 seconds.'**
  String settingsRolesRevokeBody(String wallet, String role);

  /// No description provided for @settingsRolesRevokeConfirm.
  ///
  /// In en, this message translates to:
  /// **'Remove role'**
  String get settingsRolesRevokeConfirm;

  /// No description provided for @settingsRolesRevoked.
  ///
  /// In en, this message translates to:
  /// **'Role removed'**
  String get settingsRolesRevoked;

  /// No description provided for @settingsRolesFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not change the role: {error}'**
  String settingsRolesFailed(String error);

  /// No description provided for @legendHelpKeyboard.
  ///
  /// In en, this message translates to:
  /// **'Keyboard'**
  String get legendHelpKeyboard;

  /// No description provided for @legendHelpKeyboardDesc.
  ///
  /// In en, this message translates to:
  /// **'Tab moves between nodes, arrows move the selection (Shift: further), Enter opens the inspector, C then Tab and Enter connects two nodes'**
  String get legendHelpKeyboardDesc;

  /// No description provided for @legendKbNodeSelected.
  ///
  /// In en, this message translates to:
  /// **'{title}, node {index} of {count}'**
  String legendKbNodeSelected(String title, int index, int count);

  /// No description provided for @legendKbConnectStart.
  ///
  /// In en, this message translates to:
  /// **'Connecting from {title}. Tab to a target, Enter to connect, Escape to cancel.'**
  String legendKbConnectStart(String title);

  /// No description provided for @legendKbConnectTarget.
  ///
  /// In en, this message translates to:
  /// **'Target {title}. Enter to connect.'**
  String legendKbConnectTarget(String title);

  /// No description provided for @legendKbConnectCancelled.
  ///
  /// In en, this message translates to:
  /// **'Connection cancelled'**
  String get legendKbConnectCancelled;

  /// No description provided for @legendKbNoInput.
  ///
  /// In en, this message translates to:
  /// **'{title} has no input'**
  String legendKbNoInput(String title);

  /// No description provided for @legendKbInspectorOpen.
  ///
  /// In en, this message translates to:
  /// **'Editing {title} in the inspector'**
  String legendKbInspectorOpen(String title);

  /// No description provided for @embassyNodeAppTitle.
  ///
  /// In en, this message translates to:
  /// **'Embassy node'**
  String get embassyNodeAppTitle;

  /// No description provided for @embassyConnectTitle.
  ///
  /// In en, this message translates to:
  /// **'Connect to an Embassy node'**
  String get embassyConnectTitle;

  /// No description provided for @embassyConnectDescription.
  ///
  /// In en, this message translates to:
  /// **'Enter the HTTPS address provided by your organization. You’ll sign in with a wallet on that node.'**
  String get embassyConnectDescription;

  /// No description provided for @embassyConnectHint.
  ///
  /// In en, this message translates to:
  /// **'https://node.example.org:8443'**
  String get embassyConnectHint;

  /// No description provided for @embassyConnectAction.
  ///
  /// In en, this message translates to:
  /// **'Continue'**
  String get embassyConnectAction;

  /// No description provided for @embassyChangeNode.
  ///
  /// In en, this message translates to:
  /// **'Change node'**
  String get embassyChangeNode;

  /// No description provided for @embassyInvalidAddress.
  ///
  /// In en, this message translates to:
  /// **'Enter an HTTPS address with a host and optional port, without a path or credentials.'**
  String get embassyInvalidAddress;

  /// No description provided for @embassyInvalidConfig.
  ///
  /// In en, this message translates to:
  /// **'Check EMBASSY_NODE_URL in the web build. Use an HTTPS address with a host and optional port.'**
  String get embassyInvalidConfig;

  /// No description provided for @embassyNodeLoginEyebrow.
  ///
  /// In en, this message translates to:
  /// **'Embassy node'**
  String get embassyNodeLoginEyebrow;

  /// No description provided for @embassyNodeLoginTitle.
  ///
  /// In en, this message translates to:
  /// **'Sign in to this node'**
  String get embassyNodeLoginTitle;

  /// No description provided for @embassyNodeLoginLede.
  ///
  /// In en, this message translates to:
  /// **'Sign a one-time message with a wallet that has a role on this node. The signature only proves the wallet is yours; nothing is sent on-chain.'**
  String get embassyNodeLoginLede;

  /// No description provided for @embassyNodeLoginCta.
  ///
  /// In en, this message translates to:
  /// **'Connect wallet and sign'**
  String get embassyNodeLoginCta;

  /// No description provided for @embassyNodeAddressLabel.
  ///
  /// In en, this message translates to:
  /// **'Node API'**
  String get embassyNodeAddressLabel;

  /// No description provided for @embassyNodeNetworkWrong.
  ///
  /// In en, this message translates to:
  /// **'Your wallet is on another network. Signatures on this node are made for Monad testnet.'**
  String get embassyNodeNetworkWrong;

  /// No description provided for @embassyNodeNetworkSwitch.
  ///
  /// In en, this message translates to:
  /// **'Switch to Monad testnet'**
  String get embassyNodeNetworkSwitch;

  /// No description provided for @embassyProfileTitle.
  ///
  /// In en, this message translates to:
  /// **'Profile'**
  String get embassyProfileTitle;

  /// No description provided for @embassyProfileWallet.
  ///
  /// In en, this message translates to:
  /// **'Wallet'**
  String get embassyProfileWallet;

  /// No description provided for @embassyProfileNode.
  ///
  /// In en, this message translates to:
  /// **'Connected node'**
  String get embassyProfileNode;

  /// No description provided for @embassyProfileSession.
  ///
  /// In en, this message translates to:
  /// **'Session ends'**
  String get embassyProfileSession;

  /// No description provided for @embassyProfileSessionHint.
  ///
  /// In en, this message translates to:
  /// **'Renews by itself while the panel is open.'**
  String get embassyProfileSessionHint;

  /// No description provided for @embassyProfileRoles.
  ///
  /// In en, this message translates to:
  /// **'Roles'**
  String get embassyProfileRoles;

  /// No description provided for @embassyProfileRoleOwner.
  ///
  /// In en, this message translates to:
  /// **'Signs Officer changes and freezes the node in an emergency.'**
  String get embassyProfileRoleOwner;

  /// No description provided for @embassyProfileRoleOperator.
  ///
  /// In en, this message translates to:
  /// **'Manages tools, policies, jobs and node settings, and proposes Officer changes.'**
  String get embassyProfileRoleOperator;

  /// No description provided for @embassyProfileRoleOfficer.
  ///
  /// In en, this message translates to:
  /// **'Signs agreements, approves reports and incoming jobs.'**
  String get embassyProfileRoleOfficer;

  /// No description provided for @embassyProfileRoleAuditor.
  ///
  /// In en, this message translates to:
  /// **'Reads agreements, runs and the audit log.'**
  String get embassyProfileRoleAuditor;

  /// No description provided for @embassySendJobTitle.
  ///
  /// In en, this message translates to:
  /// **'Send remote job'**
  String get embassySendJobTitle;

  /// No description provided for @embassySendJobHint.
  ///
  /// In en, this message translates to:
  /// **'The data travels encrypted. Only its hash goes on chain.'**
  String get embassySendJobHint;

  /// No description provided for @embassyRemoteJobTitle.
  ///
  /// In en, this message translates to:
  /// **'Remote job'**
  String get embassyRemoteJobTitle;

  /// No description provided for @embassyRemoteJobProgress.
  ///
  /// In en, this message translates to:
  /// **'Progress'**
  String get embassyRemoteJobProgress;

  /// No description provided for @embassyRemoteJobWaiting.
  ///
  /// In en, this message translates to:
  /// **'No result yet. This page updates by itself.'**
  String get embassyRemoteJobWaiting;

  /// No description provided for @embassyRemoteJobNoResult.
  ///
  /// In en, this message translates to:
  /// **'This job ended without a result.'**
  String get embassyRemoteJobNoResult;

  /// No description provided for @embassyDryRunning.
  ///
  /// In en, this message translates to:
  /// **'The dry run is in progress. It can take a few minutes.'**
  String get embassyDryRunning;

  /// No description provided for @embassyNodeSignOut.
  ///
  /// In en, this message translates to:
  /// **'Sign out'**
  String get embassyNodeSignOut;

  /// No description provided for @embassyNodeRoleOwner.
  ///
  /// In en, this message translates to:
  /// **'Owner'**
  String get embassyNodeRoleOwner;

  /// No description provided for @embassyNodeRoleOperator.
  ///
  /// In en, this message translates to:
  /// **'Operator'**
  String get embassyNodeRoleOperator;

  /// No description provided for @embassyNodeRoleOfficer.
  ///
  /// In en, this message translates to:
  /// **'Officer'**
  String get embassyNodeRoleOfficer;

  /// No description provided for @embassyNodeRoleAuditor.
  ///
  /// In en, this message translates to:
  /// **'Auditor'**
  String get embassyNodeRoleAuditor;

  /// No description provided for @embassyNodeLive.
  ///
  /// In en, this message translates to:
  /// **'Live'**
  String get embassyNodeLive;

  /// No description provided for @embassyNodeLivePaused.
  ///
  /// In en, this message translates to:
  /// **'Live updates paused'**
  String get embassyNodeLivePaused;

  /// No description provided for @embassyToolClass.
  ///
  /// In en, this message translates to:
  /// **'Data class'**
  String get embassyToolClass;

  /// No description provided for @embassyToolSearch.
  ///
  /// In en, this message translates to:
  /// **'Search by name, description, service or endpoint'**
  String get embassyToolSearch;

  /// No description provided for @embassyToolEnabled.
  ///
  /// In en, this message translates to:
  /// **'Enabled'**
  String get embassyToolEnabled;

  /// No description provided for @embassyToolDisabled.
  ///
  /// In en, this message translates to:
  /// **'Disabled'**
  String get embassyToolDisabled;

  /// No description provided for @embassyToolResults.
  ///
  /// In en, this message translates to:
  /// **'{shown} / {total} tools'**
  String embassyToolResults(Object shown, Object total);

  /// No description provided for @embassyToolAdd.
  ///
  /// In en, this message translates to:
  /// **'Add tools'**
  String get embassyToolAdd;

  /// No description provided for @embassyJobsLegacy.
  ///
  /// In en, this message translates to:
  /// **'This node does not provide a pending total. Check the next page for more jobs.'**
  String get embassyJobsLegacy;

  /// No description provided for @embassyAuditMemory.
  ///
  /// In en, this message translates to:
  /// **'Verification and signed export require a persistent audit log.'**
  String get embassyAuditMemory;

  /// No description provided for @embassyAuditRange.
  ///
  /// In en, this message translates to:
  /// **'The end must be on or after the start.'**
  String get embassyAuditRange;

  /// No description provided for @embassyAuditLogChained.
  ///
  /// In en, this message translates to:
  /// **'Hash chain enabled'**
  String get embassyAuditLogChained;

  /// No description provided for @embassyAuditLogMemory.
  ///
  /// In en, this message translates to:
  /// **'In-memory log · No hash chain'**
  String get embassyAuditLogMemory;

  /// No description provided for @embassyAuditPickDate.
  ///
  /// In en, this message translates to:
  /// **'Choose date'**
  String get embassyAuditPickDate;

  /// No description provided for @embassyAuditPending.
  ///
  /// In en, this message translates to:
  /// **'Changes are not applied yet.'**
  String get embassyAuditPending;

  /// No description provided for @embassyNodeAccount.
  ///
  /// In en, this message translates to:
  /// **'Node account'**
  String get embassyNodeAccount;

  /// No description provided for @embassyLeave.
  ///
  /// In en, this message translates to:
  /// **'Discard changes and leave?'**
  String get embassyLeave;

  /// No description provided for @embassyStay.
  ///
  /// In en, this message translates to:
  /// **'Keep editing'**
  String get embassyStay;

  /// No description provided for @embassyDiscard.
  ///
  /// In en, this message translates to:
  /// **'Discard and leave'**
  String get embassyDiscard;

  /// No description provided for @embassyCopyValue.
  ///
  /// In en, this message translates to:
  /// **'Copy {label}'**
  String embassyCopyValue(Object label);

  /// No description provided for @embassyCopied.
  ///
  /// In en, this message translates to:
  /// **'Copied'**
  String get embassyCopied;

  /// No description provided for @embassyCopyError.
  ///
  /// In en, this message translates to:
  /// **'Could not copy. Select the text to copy it manually.'**
  String get embassyCopyError;

  /// No description provided for @embassyLinkNone.
  ///
  /// In en, this message translates to:
  /// **'No active link'**
  String get embassyLinkNone;

  /// No description provided for @embassyJobResults.
  ///
  /// In en, this message translates to:
  /// **'Job output'**
  String get embassyJobResults;

  /// No description provided for @embassyNodeFilteredEmpty.
  ///
  /// In en, this message translates to:
  /// **'No matches for this filter.'**
  String get embassyNodeFilteredEmpty;

  /// No description provided for @embassyChainUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Could not read the on-chain audit head.'**
  String get embassyChainUnavailable;

  /// No description provided for @embassyNodeHealth.
  ///
  /// In en, this message translates to:
  /// **'Component status'**
  String get embassyNodeHealth;

  /// No description provided for @embassyHealthDb.
  ///
  /// In en, this message translates to:
  /// **'Database'**
  String get embassyHealthDb;

  /// No description provided for @embassyHealthRpc.
  ///
  /// In en, this message translates to:
  /// **'RPC'**
  String get embassyHealthRpc;

  /// No description provided for @embassyHealthLlm.
  ///
  /// In en, this message translates to:
  /// **'Language model'**
  String get embassyHealthLlm;

  /// No description provided for @embassyHealthPeers.
  ///
  /// In en, this message translates to:
  /// **'Peers'**
  String get embassyHealthPeers;

  /// No description provided for @embassyHealthWorker.
  ///
  /// In en, this message translates to:
  /// **'Chain worker'**
  String get embassyHealthWorker;

  /// No description provided for @embassyHealthLag.
  ///
  /// In en, this message translates to:
  /// **'Listener lag'**
  String get embassyHealthLag;

  /// No description provided for @embassyHealthOk.
  ///
  /// In en, this message translates to:
  /// **'Healthy'**
  String get embassyHealthOk;

  /// No description provided for @embassyHealthDegraded.
  ///
  /// In en, this message translates to:
  /// **'Degraded'**
  String get embassyHealthDegraded;

  /// No description provided for @embassyHealthDown.
  ///
  /// In en, this message translates to:
  /// **'Down'**
  String get embassyHealthDown;

  /// No description provided for @embassyHealthDisabled.
  ///
  /// In en, this message translates to:
  /// **'Disabled'**
  String get embassyHealthDisabled;

  /// No description provided for @embassyHealthUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown'**
  String get embassyHealthUnknown;

  /// No description provided for @embassyDashUninitialized.
  ///
  /// In en, this message translates to:
  /// **'Not set up'**
  String get embassyDashUninitialized;

  /// No description provided for @embassyDashLocked.
  ///
  /// In en, this message translates to:
  /// **'Locked'**
  String get embassyDashLocked;

  /// No description provided for @embassyDashKeysReady.
  ///
  /// In en, this message translates to:
  /// **'Keys ready'**
  String get embassyDashKeysReady;

  /// No description provided for @embassyDashRegistering.
  ///
  /// In en, this message translates to:
  /// **'Registering'**
  String get embassyDashRegistering;

  /// No description provided for @embassyAuditFilters.
  ///
  /// In en, this message translates to:
  /// **'Filters'**
  String get embassyAuditFilters;

  /// No description provided for @embassyAuditDateHint.
  ///
  /// In en, this message translates to:
  /// **'YYYY-MM-DD'**
  String get embassyAuditDateHint;

  /// No description provided for @embassyAuditLogin.
  ///
  /// In en, this message translates to:
  /// **'Signed in'**
  String get embassyAuditLogin;

  /// No description provided for @embassyAuditLoginFailed.
  ///
  /// In en, this message translates to:
  /// **'Sign-in failed'**
  String get embassyAuditLoginFailed;

  /// No description provided for @embassyAuditLoginDenied.
  ///
  /// In en, this message translates to:
  /// **'Sign-in denied'**
  String get embassyAuditLoginDenied;

  /// No description provided for @embassyAuditAccessDenied.
  ///
  /// In en, this message translates to:
  /// **'Access denied'**
  String get embassyAuditAccessDenied;

  /// No description provided for @embassyAuditViewed.
  ///
  /// In en, this message translates to:
  /// **'Audit log viewed'**
  String get embassyAuditViewed;

  /// No description provided for @embassyAuditCreated.
  ///
  /// In en, this message translates to:
  /// **'Export created'**
  String get embassyAuditCreated;

  /// No description provided for @embassyAuditApproved.
  ///
  /// In en, this message translates to:
  /// **'Report approved'**
  String get embassyAuditApproved;

  /// No description provided for @embassyAuditRejected.
  ///
  /// In en, this message translates to:
  /// **'Report rejected'**
  String get embassyAuditRejected;

  /// No description provided for @embassyAuditVerified.
  ///
  /// In en, this message translates to:
  /// **'Integrity verified'**
  String get embassyAuditVerified;

  /// No description provided for @embassyAuditFailed.
  ///
  /// In en, this message translates to:
  /// **'Integrity check failed'**
  String get embassyAuditFailed;

  /// No description provided for @embassyAuditHealthAlert.
  ///
  /// In en, this message translates to:
  /// **'Health alert'**
  String get embassyAuditHealthAlert;

  /// No description provided for @embassyAuditHealthResolved.
  ///
  /// In en, this message translates to:
  /// **'Component recovered'**
  String get embassyAuditHealthResolved;

  /// No description provided for @embassyEventAgentBound.
  ///
  /// In en, this message translates to:
  /// **'Agent bound'**
  String get embassyEventAgentBound;

  /// No description provided for @embassyEventAgentUnbound.
  ///
  /// In en, this message translates to:
  /// **'Assignment removed'**
  String get embassyEventAgentUnbound;

  /// No description provided for @embassyEventAgreementCancelRequested.
  ///
  /// In en, this message translates to:
  /// **'Agreement cancellation requested'**
  String get embassyEventAgreementCancelRequested;

  /// No description provided for @embassyEventAgreementLoreSet.
  ///
  /// In en, this message translates to:
  /// **'Agreement Lore setting changed'**
  String get embassyEventAgreementLoreSet;

  /// No description provided for @embassyEventAgreementReceived.
  ///
  /// In en, this message translates to:
  /// **'Agreement proposal received'**
  String get embassyEventAgreementReceived;

  /// No description provided for @embassyEventAgreementWithdrawn.
  ///
  /// In en, this message translates to:
  /// **'Agreement proposal withdrawn'**
  String get embassyEventAgreementWithdrawn;

  /// No description provided for @embassyEventAssistantPreview.
  ///
  /// In en, this message translates to:
  /// **'Assistant preview created'**
  String get embassyEventAssistantPreview;

  /// No description provided for @embassyEventBackupCreated.
  ///
  /// In en, this message translates to:
  /// **'Backup created'**
  String get embassyEventBackupCreated;

  /// No description provided for @embassyEventBlobExpired.
  ///
  /// In en, this message translates to:
  /// **'Stored file expired'**
  String get embassyEventBlobExpired;

  /// No description provided for @embassyEventDungeonMasterTurn.
  ///
  /// In en, this message translates to:
  /// **'Dungeon Master replied'**
  String get embassyEventDungeonMasterTurn;

  /// No description provided for @embassyEventJobCancelRequested.
  ///
  /// In en, this message translates to:
  /// **'Remote job cancellation requested'**
  String get embassyEventJobCancelRequested;

  /// No description provided for @embassyEventJobStatusChanged.
  ///
  /// In en, this message translates to:
  /// **'Remote job status changed'**
  String get embassyEventJobStatusChanged;

  /// No description provided for @embassyEventLinkScopeAttached.
  ///
  /// In en, this message translates to:
  /// **'Scope attached to tool link'**
  String get embassyEventLinkScopeAttached;

  /// No description provided for @embassyEventNodeRotationConfirmed.
  ///
  /// In en, this message translates to:
  /// **'Node key rotation confirmed'**
  String get embassyEventNodeRotationConfirmed;

  /// No description provided for @embassyEventNodeRotationSubmitted.
  ///
  /// In en, this message translates to:
  /// **'Node key rotation submitted'**
  String get embassyEventNodeRotationSubmitted;

  /// No description provided for @embassyEventPeerMessageRefused.
  ///
  /// In en, this message translates to:
  /// **'Peer message refused'**
  String get embassyEventPeerMessageRefused;

  /// No description provided for @embassyEventPeerPairRequested.
  ///
  /// In en, this message translates to:
  /// **'Pairing requested'**
  String get embassyEventPeerPairRequested;

  /// No description provided for @embassyEventPolicyDeleted.
  ///
  /// In en, this message translates to:
  /// **'Policy rule deleted'**
  String get embassyEventPolicyDeleted;

  /// No description provided for @embassyEventPolicyUpdated.
  ///
  /// In en, this message translates to:
  /// **'Policy rule updated'**
  String get embassyEventPolicyUpdated;

  /// No description provided for @embassyEventReportAnchorFailed.
  ///
  /// In en, this message translates to:
  /// **'Report could not be anchored'**
  String get embassyEventReportAnchorFailed;

  /// No description provided for @embassyEventReportAnchorSubmitted.
  ///
  /// In en, this message translates to:
  /// **'Report hash sent to the chain'**
  String get embassyEventReportAnchorSubmitted;

  /// No description provided for @embassyEventReportDownloaded.
  ///
  /// In en, this message translates to:
  /// **'Report downloaded'**
  String get embassyEventReportDownloaded;

  /// No description provided for @embassyEventReportLoreIndexFailed.
  ///
  /// In en, this message translates to:
  /// **'Report could not be added to Lore'**
  String get embassyEventReportLoreIndexFailed;

  /// No description provided for @embassyEventReportLoreIndexed.
  ///
  /// In en, this message translates to:
  /// **'Report added to Lore'**
  String get embassyEventReportLoreIndexed;

  /// No description provided for @embassyEventReportLoreRemoved.
  ///
  /// In en, this message translates to:
  /// **'Report removed from Lore'**
  String get embassyEventReportLoreRemoved;

  /// No description provided for @embassyEventReportPreviewed.
  ///
  /// In en, this message translates to:
  /// **'Report viewed'**
  String get embassyEventReportPreviewed;

  /// No description provided for @embassyEventReportReceiptConfirmed.
  ///
  /// In en, this message translates to:
  /// **'Report receipt confirmed'**
  String get embassyEventReportReceiptConfirmed;

  /// No description provided for @embassyEventReportReceived.
  ///
  /// In en, this message translates to:
  /// **'Report received'**
  String get embassyEventReportReceived;

  /// No description provided for @embassyEventServiceAuthSet.
  ///
  /// In en, this message translates to:
  /// **'Service credentials saved'**
  String get embassyEventServiceAuthSet;

  /// No description provided for @embassyEventTamperDetected.
  ///
  /// In en, this message translates to:
  /// **'Tampering detected'**
  String get embassyEventTamperDetected;

  /// No description provided for @embassyEventTemplateCreated.
  ///
  /// In en, this message translates to:
  /// **'Template created'**
  String get embassyEventTemplateCreated;

  /// No description provided for @embassyEventTemplateWorkspace.
  ///
  /// In en, this message translates to:
  /// **'Template workspace changed'**
  String get embassyEventTemplateWorkspace;

  /// No description provided for @embassyEventToolCalled.
  ///
  /// In en, this message translates to:
  /// **'Tool called'**
  String get embassyEventToolCalled;

  /// No description provided for @embassyEventToolClassified.
  ///
  /// In en, this message translates to:
  /// **'Tool access or data class changed'**
  String get embassyEventToolClassified;

  /// No description provided for @embassyEventToolTested.
  ///
  /// In en, this message translates to:
  /// **'Tool tested'**
  String get embassyEventToolTested;

  /// No description provided for @embassyEventToolsImported.
  ///
  /// In en, this message translates to:
  /// **'Tools imported'**
  String get embassyEventToolsImported;

  /// No description provided for @embassyEventToolsResyncPending.
  ///
  /// In en, this message translates to:
  /// **'Tool update awaiting approval'**
  String get embassyEventToolsResyncPending;

  /// No description provided for @embassyEventToolsResynced.
  ///
  /// In en, this message translates to:
  /// **'Tools updated'**
  String get embassyEventToolsResynced;

  /// No description provided for @embassyNodeRequestId.
  ///
  /// In en, this message translates to:
  /// **'Request {id}'**
  String embassyNodeRequestId(String id);

  /// No description provided for @embassyNodeErrUnreachable.
  ///
  /// In en, this message translates to:
  /// **'The node did not answer.'**
  String get embassyNodeErrUnreachable;

  /// No description provided for @embassyNodeErrUnreachableNext.
  ///
  /// In en, this message translates to:
  /// **'Check the node address and that the node is running. If this page is served from another address, add it to EMBASSY_CORS_ORIGINS on the node.'**
  String get embassyNodeErrUnreachableNext;

  /// No description provided for @embassyNodeErrWalletUnavailable.
  ///
  /// In en, this message translates to:
  /// **'No wallet answered.'**
  String get embassyNodeErrWalletUnavailable;

  /// No description provided for @embassyNodeErrWalletUnavailableNext.
  ///
  /// In en, this message translates to:
  /// **'Install or unlock MetaMask, then try again.'**
  String get embassyNodeErrWalletUnavailableNext;

  /// No description provided for @embassyNodeErrGoogleWallet.
  ///
  /// In en, this message translates to:
  /// **'Your Google wallet could not be opened.'**
  String get embassyNodeErrGoogleWallet;

  /// No description provided for @embassyNodeErrGoogleWalletNext.
  ///
  /// In en, this message translates to:
  /// **'Try again in a minute, or sign in with MetaMask.'**
  String get embassyNodeErrGoogleWalletNext;

  /// No description provided for @embassyNodeErrGoogleSignature.
  ///
  /// In en, this message translates to:
  /// **'Your Google wallet did not sign.'**
  String get embassyNodeErrGoogleSignature;

  /// No description provided for @embassyNodeErrGoogleSignatureNext.
  ///
  /// In en, this message translates to:
  /// **'Nothing was changed. Try again; if it repeats, sign out and continue with Google again.'**
  String get embassyNodeErrGoogleSignatureNext;

  /// No description provided for @embassyGoogleWalletNoRole.
  ///
  /// In en, this message translates to:
  /// **'This is your Google wallet. To use this node, its owner must give this address a role.'**
  String get embassyGoogleWalletNoRole;

  /// No description provided for @embassyNodeErrSignCancelled.
  ///
  /// In en, this message translates to:
  /// **'The wallet did not return a signature.'**
  String get embassyNodeErrSignCancelled;

  /// No description provided for @embassyNodeErrSignCancelledNext.
  ///
  /// In en, this message translates to:
  /// **'Nothing was changed. Check the selected account and pending wallet requests, then try again.'**
  String get embassyNodeErrSignCancelledNext;

  /// No description provided for @embassyLocalNetworkRequired.
  ///
  /// In en, this message translates to:
  /// **'This signature requires the local Hardhat network.'**
  String get embassyLocalNetworkRequired;

  /// No description provided for @embassyLocalNetworkNext.
  ///
  /// In en, this message translates to:
  /// **'Select Hardhat (31337) in your wallet and sign again. To add the network, use http://127.0.0.1:18545 and the ETH symbol.'**
  String get embassyLocalNetworkNext;

  /// No description provided for @embassyNodeErrMessageMismatch.
  ///
  /// In en, this message translates to:
  /// **'The node asked this wallet to sign an unexpected message.'**
  String get embassyNodeErrMessageMismatch;

  /// No description provided for @embassyNodeErrMessageMismatchNext.
  ///
  /// In en, this message translates to:
  /// **'Do not sign it. Check that the address above is your node.'**
  String get embassyNodeErrMessageMismatchNext;

  /// No description provided for @embassyNodeErrNoRole.
  ///
  /// In en, this message translates to:
  /// **'This wallet has no role on this node.'**
  String get embassyNodeErrNoRole;

  /// No description provided for @embassyNodeErrNoRoleNext.
  ///
  /// In en, this message translates to:
  /// **'Ask the node owner to add this wallet as an operator, officer or auditor.'**
  String get embassyNodeErrNoRoleNext;

  /// No description provided for @embassyNodeErrDigestMismatch.
  ///
  /// In en, this message translates to:
  /// **'What the node asked to sign does not match the fields shown.'**
  String get embassyNodeErrDigestMismatch;

  /// No description provided for @embassyNodeErrDigestMismatchNext.
  ///
  /// In en, this message translates to:
  /// **'Do not sign. Reload the page; if it happens again, check the node\'s logs.'**
  String get embassyNodeErrDigestMismatchNext;

  /// No description provided for @embassyNodeErrUnknown.
  ///
  /// In en, this message translates to:
  /// **'The node refused the request.'**
  String get embassyNodeErrUnknown;

  /// No description provided for @embassySignTitle.
  ///
  /// In en, this message translates to:
  /// **'Review before signing'**
  String get embassySignTitle;

  /// No description provided for @embassySignLede.
  ///
  /// In en, this message translates to:
  /// **'Your wallet will sign exactly these fields. The digest was recomputed on this device.'**
  String get embassySignLede;

  /// No description provided for @embassySignType.
  ///
  /// In en, this message translates to:
  /// **'Type'**
  String get embassySignType;

  /// No description provided for @embassySignContract.
  ///
  /// In en, this message translates to:
  /// **'Contract'**
  String get embassySignContract;

  /// No description provided for @embassySignChain.
  ///
  /// In en, this message translates to:
  /// **'Chain'**
  String get embassySignChain;

  /// No description provided for @embassySignDigest.
  ///
  /// In en, this message translates to:
  /// **'Digest'**
  String get embassySignDigest;

  /// No description provided for @embassySignDigestOk.
  ///
  /// In en, this message translates to:
  /// **'Digest matches the node'**
  String get embassySignDigestOk;

  /// No description provided for @embassySignCta.
  ///
  /// In en, this message translates to:
  /// **'Sign with wallet'**
  String get embassySignCta;

  /// No description provided for @embassySignCancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get embassySignCancel;

  /// No description provided for @embassyNodeErrBadResponse.
  ///
  /// In en, this message translates to:
  /// **'The node answered in a form this dashboard cannot read.'**
  String get embassyNodeErrBadResponse;

  /// No description provided for @embassyNodeErrBadResponseNext.
  ///
  /// In en, this message translates to:
  /// **'The dashboard and the node may be different versions. Update one to match the other.'**
  String get embassyNodeErrBadResponseNext;

  /// No description provided for @embassyNodeNavDashboard.
  ///
  /// In en, this message translates to:
  /// **'Dashboard'**
  String get embassyNodeNavDashboard;

  /// No description provided for @embassyNodeNavTools.
  ///
  /// In en, this message translates to:
  /// **'Tools'**
  String get embassyNodeNavTools;

  /// No description provided for @embassyNodeNavAgreements.
  ///
  /// In en, this message translates to:
  /// **'Agreements'**
  String get embassyNodeNavAgreements;

  /// No description provided for @embassyNodeNavRuns.
  ///
  /// In en, this message translates to:
  /// **'Jobs'**
  String get embassyNodeNavRuns;

  /// No description provided for @embassyNodeNavAudit.
  ///
  /// In en, this message translates to:
  /// **'Audit'**
  String get embassyNodeNavAudit;

  /// No description provided for @embassyNodeNotSetUp.
  ///
  /// In en, this message translates to:
  /// **'This node is not set up yet. The owner sets it up before anyone can sign in.'**
  String get embassyNodeNotSetUp;

  /// No description provided for @embassyNodeOpenSetup.
  ///
  /// In en, this message translates to:
  /// **'Set up this node'**
  String get embassyNodeOpenSetup;

  /// No description provided for @embassySetupTitle.
  ///
  /// In en, this message translates to:
  /// **'Set up this node'**
  String get embassySetupTitle;

  /// No description provided for @embassySetupLede.
  ///
  /// In en, this message translates to:
  /// **'Four steps: lock the key vault with a passphrase, create the node keys, sign the registration with the owner wallet, and wait for it on Monad testnet.'**
  String get embassySetupLede;

  /// No description provided for @embassySetupStepVault.
  ///
  /// In en, this message translates to:
  /// **'Passphrase'**
  String get embassySetupStepVault;

  /// No description provided for @embassySetupStepKeys.
  ///
  /// In en, this message translates to:
  /// **'Keys'**
  String get embassySetupStepKeys;

  /// No description provided for @embassySetupStepOwner.
  ///
  /// In en, this message translates to:
  /// **'Owner signature'**
  String get embassySetupStepOwner;

  /// No description provided for @embassySetupStepRegister.
  ///
  /// In en, this message translates to:
  /// **'Registration'**
  String get embassySetupStepRegister;

  /// No description provided for @embassySetupVaultLede.
  ///
  /// In en, this message translates to:
  /// **'The passphrase encrypts the node\'s keys on disk. It is needed after every restart and cannot be recovered. At least {min} characters.'**
  String embassySetupVaultLede(int min);

  /// No description provided for @embassySetupPassphrase.
  ///
  /// In en, this message translates to:
  /// **'Passphrase'**
  String get embassySetupPassphrase;

  /// No description provided for @embassySetupPassphraseAgain.
  ///
  /// In en, this message translates to:
  /// **'Passphrase again'**
  String get embassySetupPassphraseAgain;

  /// No description provided for @embassySetupPassTooShort.
  ///
  /// In en, this message translates to:
  /// **'Use at least {min} characters.'**
  String embassySetupPassTooShort(int min);

  /// No description provided for @embassySetupPassMismatch.
  ///
  /// In en, this message translates to:
  /// **'The two passphrases differ.'**
  String get embassySetupPassMismatch;

  /// No description provided for @embassySetupVaultCta.
  ///
  /// In en, this message translates to:
  /// **'Create vault'**
  String get embassySetupVaultCta;

  /// No description provided for @embassySetupUnlockTitle.
  ///
  /// In en, this message translates to:
  /// **'Unlock the vault'**
  String get embassySetupUnlockTitle;

  /// No description provided for @embassySetupUnlockLede.
  ///
  /// In en, this message translates to:
  /// **'The node restarted and its keys are locked. Enter the vault passphrase to continue.'**
  String get embassySetupUnlockLede;

  /// No description provided for @embassySetupUnlockCta.
  ///
  /// In en, this message translates to:
  /// **'Unlock'**
  String get embassySetupUnlockCta;

  /// No description provided for @embassySetupKeysLede.
  ///
  /// In en, this message translates to:
  /// **'Creates the node\'s operator wallet and its encryption keys inside the vault. The private keys never leave the node.'**
  String get embassySetupKeysLede;

  /// No description provided for @embassySetupKeysCta.
  ///
  /// In en, this message translates to:
  /// **'Create keys'**
  String get embassySetupKeysCta;

  /// No description provided for @embassySetupOwnerLede.
  ///
  /// In en, this message translates to:
  /// **'The owner wallet approves this node on the Registry. It must be a different wallet from the node\'s operator wallet; it only signs, it pays no gas.'**
  String get embassySetupOwnerLede;

  /// No description provided for @embassySetupOperator.
  ///
  /// In en, this message translates to:
  /// **'Operator wallet'**
  String get embassySetupOperator;

  /// No description provided for @embassySetupOwner.
  ///
  /// In en, this message translates to:
  /// **'Owner wallet'**
  String get embassySetupOwner;

  /// No description provided for @embassySetupOwnerConnect.
  ///
  /// In en, this message translates to:
  /// **'Connect owner wallet'**
  String get embassySetupOwnerConnect;

  /// No description provided for @embassySetupOwnerIsOperator.
  ///
  /// In en, this message translates to:
  /// **'This is the node\'s own operator wallet. Connect the owner\'s wallet instead.'**
  String get embassySetupOwnerIsOperator;

  /// No description provided for @embassySetupDisplayName.
  ///
  /// In en, this message translates to:
  /// **'Display name'**
  String get embassySetupDisplayName;

  /// No description provided for @embassySetupBlobEndpoint.
  ///
  /// In en, this message translates to:
  /// **'Blob endpoint'**
  String get embassySetupBlobEndpoint;

  /// No description provided for @embassySetupBlobHelper.
  ///
  /// In en, this message translates to:
  /// **'Public address where peers fetch encrypted payloads from this node (port 8098).'**
  String get embassySetupBlobHelper;

  /// No description provided for @embassySetupRegisterCta.
  ///
  /// In en, this message translates to:
  /// **'Review and sign registration'**
  String get embassySetupRegisterCta;

  /// No description provided for @embassySetupRegisteringLede.
  ///
  /// In en, this message translates to:
  /// **'The registration is on its way to the Registry. This page updates when the transaction is final.'**
  String get embassySetupRegisteringLede;

  /// No description provided for @embassySetupDoneTitle.
  ///
  /// In en, this message translates to:
  /// **'Registered'**
  String get embassySetupDoneTitle;

  /// No description provided for @embassySetupDoneLede.
  ///
  /// In en, this message translates to:
  /// **'The node is on the Registry. Sign in with the owner or an operator wallet.'**
  String get embassySetupDoneLede;

  /// No description provided for @embassySetupGoSignIn.
  ///
  /// In en, this message translates to:
  /// **'Go to sign-in'**
  String get embassySetupGoSignIn;

  /// No description provided for @embassySetupKeyVersion.
  ///
  /// In en, this message translates to:
  /// **'Key version'**
  String get embassySetupKeyVersion;

  /// No description provided for @embassySetupTx.
  ///
  /// In en, this message translates to:
  /// **'Transaction'**
  String get embassySetupTx;

  /// No description provided for @embassyDashLede.
  ///
  /// In en, this message translates to:
  /// **'Node status, registration details and recent activity.'**
  String get embassyDashLede;

  /// No description provided for @embassyDashNotRegistered.
  ///
  /// In en, this message translates to:
  /// **'This node is not registered yet; peers cannot reach it.'**
  String get embassyDashNotRegistered;

  /// No description provided for @embassyDashIdentity.
  ///
  /// In en, this message translates to:
  /// **'Identity'**
  String get embassyDashIdentity;

  /// No description provided for @embassyDashNodeIdentity.
  ///
  /// In en, this message translates to:
  /// **'Node identity'**
  String get embassyDashNodeIdentity;

  /// No description provided for @embassyDashState.
  ///
  /// In en, this message translates to:
  /// **'Setup state'**
  String get embassyDashState;

  /// No description provided for @embassyDashActivity.
  ///
  /// In en, this message translates to:
  /// **'Recent activity'**
  String get embassyDashActivity;

  /// No description provided for @embassyDashAllActivity.
  ///
  /// In en, this message translates to:
  /// **'All activity'**
  String get embassyDashAllActivity;

  /// No description provided for @embassyDashNoActivity.
  ///
  /// In en, this message translates to:
  /// **'Nothing recorded yet.'**
  String get embassyDashNoActivity;

  /// No description provided for @embassyAuditType.
  ///
  /// In en, this message translates to:
  /// **'Event'**
  String get embassyAuditType;

  /// No description provided for @embassyAuditActor.
  ///
  /// In en, this message translates to:
  /// **'Actor'**
  String get embassyAuditActor;

  /// No description provided for @embassyAuditApply.
  ///
  /// In en, this message translates to:
  /// **'Apply'**
  String get embassyAuditApply;

  /// No description provided for @embassyAuditMore.
  ///
  /// In en, this message translates to:
  /// **'Load more'**
  String get embassyAuditMore;

  /// No description provided for @embassyToolsLede.
  ///
  /// In en, this message translates to:
  /// **'Services agents may use on this node. A tool you have not allowed cannot be called.'**
  String get embassyToolsLede;

  /// No description provided for @embassyToolImport.
  ///
  /// In en, this message translates to:
  /// **'Import a service'**
  String get embassyToolImport;

  /// No description provided for @embassyToolSpecUrl.
  ///
  /// In en, this message translates to:
  /// **'Spec URL'**
  String get embassyToolSpecUrl;

  /// No description provided for @embassyToolSpecPaste.
  ///
  /// In en, this message translates to:
  /// **'Or paste the spec (JSON or YAML)'**
  String get embassyToolSpecPaste;

  /// No description provided for @embassyToolBaseUri.
  ///
  /// In en, this message translates to:
  /// **'Base URI'**
  String get embassyToolBaseUri;

  /// No description provided for @embassyToolBaseHelper.
  ///
  /// In en, this message translates to:
  /// **'Where the service answers. Leave empty to resync a service that is already imported.'**
  String get embassyToolBaseHelper;

  /// No description provided for @embassyToolPreview.
  ///
  /// In en, this message translates to:
  /// **'Preview import'**
  String get embassyToolPreview;

  /// No description provided for @embassyToolService.
  ///
  /// In en, this message translates to:
  /// **'Service'**
  String get embassyToolService;

  /// No description provided for @embassyToolSkipped.
  ///
  /// In en, this message translates to:
  /// **'{count} parts of the spec were not imported:\n{list}'**
  String embassyToolSkipped(int count, String list);

  /// No description provided for @embassyToolConfidentialNote.
  ///
  /// In en, this message translates to:
  /// **'Confidential tools are never offered to agents; they can still be tested here.'**
  String get embassyToolConfidentialNote;

  /// No description provided for @embassyToolConfirm.
  ///
  /// In en, this message translates to:
  /// **'Import {count} tools'**
  String embassyToolConfirm(int count);

  /// No description provided for @embassyToolImported.
  ///
  /// In en, this message translates to:
  /// **'{count} tools imported.'**
  String embassyToolImported(int count);

  /// No description provided for @embassyToolResyncQueued.
  ///
  /// In en, this message translates to:
  /// **'The service already exists; the differences wait for approval below.'**
  String get embassyToolResyncQueued;

  /// No description provided for @embassyToolDiscover.
  ///
  /// In en, this message translates to:
  /// **'Find services'**
  String get embassyToolDiscover;

  /// No description provided for @embassyToolCidrs.
  ///
  /// In en, this message translates to:
  /// **'Address ranges'**
  String get embassyToolCidrs;

  /// No description provided for @embassyToolCidrsHelper.
  ///
  /// In en, this message translates to:
  /// **'Comma-separated CIDRs within the node\'s allowed ranges. Leave empty to look at local Docker containers.'**
  String get embassyToolCidrsHelper;

  /// No description provided for @embassyToolDiscoverCta.
  ///
  /// In en, this message translates to:
  /// **'Search'**
  String get embassyToolDiscoverCta;

  /// No description provided for @embassyToolNoCandidates.
  ///
  /// In en, this message translates to:
  /// **'No services with an OpenAPI spec were found.'**
  String get embassyToolNoCandidates;

  /// No description provided for @embassyToolUseCandidate.
  ///
  /// In en, this message translates to:
  /// **'Use'**
  String get embassyToolUseCandidate;

  /// No description provided for @embassyToolPending.
  ///
  /// In en, this message translates to:
  /// **'Waiting for approval'**
  String get embassyToolPending;

  /// No description provided for @embassyToolPendingCounts.
  ///
  /// In en, this message translates to:
  /// **'{added} added · {changed} changed · {removed} removed'**
  String embassyToolPendingCounts(int added, int changed, int removed);

  /// No description provided for @embassyToolApprove.
  ///
  /// In en, this message translates to:
  /// **'Approve'**
  String get embassyToolApprove;

  /// No description provided for @embassyToolCatalog.
  ///
  /// In en, this message translates to:
  /// **'Catalogue'**
  String get embassyToolCatalog;

  /// No description provided for @embassyToolEmpty.
  ///
  /// In en, this message translates to:
  /// **'No tools yet. Add them with “Import a service”.'**
  String get embassyToolEmpty;

  /// No description provided for @embassyToolClassPublic.
  ///
  /// In en, this message translates to:
  /// **'Public'**
  String get embassyToolClassPublic;

  /// No description provided for @embassyToolClassInternal.
  ///
  /// In en, this message translates to:
  /// **'Internal'**
  String get embassyToolClassInternal;

  /// No description provided for @embassyToolClassConfidential.
  ///
  /// In en, this message translates to:
  /// **'Confidential'**
  String get embassyToolClassConfidential;

  /// No description provided for @embassyToolAgentAccess.
  ///
  /// In en, this message translates to:
  /// **'Agents may call'**
  String get embassyToolAgentAccess;

  /// No description provided for @embassyToolTest.
  ///
  /// In en, this message translates to:
  /// **'Test'**
  String get embassyToolTest;

  /// No description provided for @embassyToolTestTitle.
  ///
  /// In en, this message translates to:
  /// **'Test the tool'**
  String get embassyToolTestTitle;

  /// No description provided for @embassyToolTestLede.
  ///
  /// In en, this message translates to:
  /// **'The service is called once. Personal data in the answer is masked.'**
  String get embassyToolTestLede;

  /// No description provided for @embassyToolArgs.
  ///
  /// In en, this message translates to:
  /// **'Parameters (JSON object)'**
  String get embassyToolArgs;

  /// No description provided for @embassyToolArgsInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid JSON object. It can be empty.'**
  String get embassyToolArgsInvalid;

  /// No description provided for @embassyToolConfirmConfidential.
  ///
  /// In en, this message translates to:
  /// **'I understand this tool returns confidential data.'**
  String get embassyToolConfirmConfidential;

  /// No description provided for @embassyToolRun.
  ///
  /// In en, this message translates to:
  /// **'Run test'**
  String get embassyToolRun;

  /// No description provided for @embassyToolRunAgain.
  ///
  /// In en, this message translates to:
  /// **'Run again'**
  String get embassyToolRunAgain;

  /// No description provided for @embassyToolAsJson.
  ///
  /// In en, this message translates to:
  /// **'Edit as JSON'**
  String get embassyToolAsJson;

  /// No description provided for @embassyToolAsForm.
  ///
  /// In en, this message translates to:
  /// **'Back to the form'**
  String get embassyToolAsForm;

  /// No description provided for @embassyToolAllOptional.
  ///
  /// In en, this message translates to:
  /// **'Every field is optional. Empty ones are not sent.'**
  String get embassyToolAllOptional;

  /// No description provided for @embassyToolEmptyOmitted.
  ///
  /// In en, this message translates to:
  /// **'Fields you leave empty are not sent.'**
  String get embassyToolEmptyOmitted;

  /// No description provided for @embassyToolNoParams.
  ///
  /// In en, this message translates to:
  /// **'This tool takes no parameters.'**
  String get embassyToolNoParams;

  /// No description provided for @embassyToolRequiredLabel.
  ///
  /// In en, this message translates to:
  /// **'{name} (required)'**
  String embassyToolRequiredLabel(String name);

  /// No description provided for @embassyToolArgRequired.
  ///
  /// In en, this message translates to:
  /// **'This parameter is required.'**
  String get embassyToolArgRequired;

  /// No description provided for @embassyToolArgType.
  ///
  /// In en, this message translates to:
  /// **'The value has the wrong type.'**
  String get embassyToolArgType;

  /// No description provided for @embassyToolArgValue.
  ///
  /// In en, this message translates to:
  /// **'The tool does not accept this value.'**
  String get embassyToolArgValue;

  /// No description provided for @embassyToolArgsUnknown.
  ///
  /// In en, this message translates to:
  /// **'This tool has no such parameter: {names}. The service was not called.'**
  String embassyToolArgsUnknown(String names);

  /// No description provided for @embassyToolArgsKnown.
  ///
  /// In en, this message translates to:
  /// **'Parameters you can use: {names}'**
  String embassyToolArgsKnown(String names);

  /// No description provided for @embassyToolArgsRejected.
  ///
  /// In en, this message translates to:
  /// **'Parameters not accepted, the service was not called'**
  String get embassyToolArgsRejected;

  /// No description provided for @embassyToolBoolUnset.
  ///
  /// In en, this message translates to:
  /// **'Do not send'**
  String get embassyToolBoolUnset;

  /// No description provided for @embassyToolBoolTrue.
  ///
  /// In en, this message translates to:
  /// **'Yes (true)'**
  String get embassyToolBoolTrue;

  /// No description provided for @embassyToolBoolFalse.
  ///
  /// In en, this message translates to:
  /// **'No (false)'**
  String get embassyToolBoolFalse;

  /// No description provided for @embassyToolConfidentialPrivate.
  ///
  /// In en, this message translates to:
  /// **'Only you see the answer. The node does not store it.'**
  String get embassyToolConfidentialPrivate;

  /// No description provided for @embassyToolTimeout.
  ///
  /// In en, this message translates to:
  /// **'The service did not answer in time'**
  String get embassyToolTimeout;

  /// No description provided for @embassyToolUnreachable.
  ///
  /// In en, this message translates to:
  /// **'The service could not be called'**
  String get embassyToolUnreachable;

  /// No description provided for @embassyToolUnreachableHelp.
  ///
  /// In en, this message translates to:
  /// **'Check that the service is running and that this node can reach its address, then run the test again.'**
  String get embassyToolUnreachableHelp;

  /// No description provided for @embassyToolHttp.
  ///
  /// In en, this message translates to:
  /// **'HTTP {status}'**
  String embassyToolHttp(int status);

  /// No description provided for @embassyToolSizeBytes.
  ///
  /// In en, this message translates to:
  /// **'{count} bytes'**
  String embassyToolSizeBytes(int count);

  /// No description provided for @embassyToolSizeKb.
  ///
  /// In en, this message translates to:
  /// **'{size} KB'**
  String embassyToolSizeKb(double size);

  /// No description provided for @embassyToolMaskedCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 value masked} other{{count} values masked}}'**
  String embassyToolMaskedCount(int count);

  /// No description provided for @embassyToolViewTable.
  ///
  /// In en, this message translates to:
  /// **'Table'**
  String get embassyToolViewTable;

  /// No description provided for @embassyToolViewRaw.
  ///
  /// In en, this message translates to:
  /// **'Raw answer'**
  String get embassyToolViewRaw;

  /// No description provided for @embassyToolCopy.
  ///
  /// In en, this message translates to:
  /// **'Copy answer'**
  String get embassyToolCopy;

  /// No description provided for @embassyToolNoRecords.
  ///
  /// In en, this message translates to:
  /// **'No records for these parameters.'**
  String get embassyToolNoRecords;

  /// No description provided for @embassyToolCutRaw.
  ///
  /// In en, this message translates to:
  /// **'The answer was cut at the 2 KB preview limit.'**
  String get embassyToolCutRaw;

  /// No description provided for @embassyToolCutRows.
  ///
  /// In en, this message translates to:
  /// **'Only the first {shown} records arrived, because the preview holds at most 2 KB. Narrow the parameters to see the ones you need.'**
  String embassyToolCutRows(int shown);

  /// No description provided for @embassyToolCutRowsOf.
  ///
  /// In en, this message translates to:
  /// **'The first {shown} of {total} records arrived, because the preview holds at most 2 KB. Narrow the parameters to see the ones you need.'**
  String embassyToolCutRowsOf(int total, int shown);

  /// No description provided for @embassyToolResultOk.
  ///
  /// In en, this message translates to:
  /// **'Succeeded'**
  String get embassyToolResultOk;

  /// No description provided for @embassyToolResultFail.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get embassyToolResultFail;

  /// No description provided for @embassyToolMs.
  ///
  /// In en, this message translates to:
  /// **'{ms} ms'**
  String embassyToolMs(int ms);

  /// No description provided for @embassyAgrTabAgreements.
  ///
  /// In en, this message translates to:
  /// **'Agreements'**
  String get embassyAgrTabAgreements;

  /// No description provided for @embassyAgrTabPartners.
  ///
  /// In en, this message translates to:
  /// **'Partners'**
  String get embassyAgrTabPartners;

  /// No description provided for @embassyAgrTabTemplates.
  ///
  /// In en, this message translates to:
  /// **'Templates'**
  String get embassyAgrTabTemplates;

  /// No description provided for @embassyAgrPropose.
  ///
  /// In en, this message translates to:
  /// **'Propose an agreement'**
  String get embassyAgrPropose;

  /// No description provided for @embassyAgrFilterStatus.
  ///
  /// In en, this message translates to:
  /// **'Status'**
  String get embassyAgrFilterStatus;

  /// No description provided for @embassyAgrFilterAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get embassyAgrFilterAll;

  /// No description provided for @embassyAgrStatusProposed.
  ///
  /// In en, this message translates to:
  /// **'Proposed'**
  String get embassyAgrStatusProposed;

  /// No description provided for @embassyAgrStatusActive.
  ///
  /// In en, this message translates to:
  /// **'Active'**
  String get embassyAgrStatusActive;

  /// No description provided for @embassyAgrStatusRejected.
  ///
  /// In en, this message translates to:
  /// **'Rejected'**
  String get embassyAgrStatusRejected;

  /// No description provided for @embassyAgrStatusCancelled.
  ///
  /// In en, this message translates to:
  /// **'Cancelled'**
  String get embassyAgrStatusCancelled;

  /// No description provided for @embassyAgrStatusExpired.
  ///
  /// In en, this message translates to:
  /// **'Expired'**
  String get embassyAgrStatusExpired;

  /// No description provided for @embassyAgrEmpty.
  ///
  /// In en, this message translates to:
  /// **'No agreements yet.'**
  String get embassyAgrEmpty;

  /// No description provided for @embassyAgrFilteredEmpty.
  ///
  /// In en, this message translates to:
  /// **'No agreements in this state'**
  String get embassyAgrFilteredEmpty;

  /// No description provided for @embassyAgrShowAll.
  ///
  /// In en, this message translates to:
  /// **'Show all'**
  String get embassyAgrShowAll;

  /// No description provided for @embassyAgrNoneSelected.
  ///
  /// In en, this message translates to:
  /// **'No agreement selected'**
  String get embassyAgrNoneSelected;

  /// No description provided for @embassyAgrRoleRequester.
  ///
  /// In en, this message translates to:
  /// **'We receive reports'**
  String get embassyAgrRoleRequester;

  /// No description provided for @embassyAgrRoleProvider.
  ///
  /// In en, this message translates to:
  /// **'We provide reports'**
  String get embassyAgrRoleProvider;

  /// No description provided for @embassyAgrRuns.
  ///
  /// In en, this message translates to:
  /// **'{used} of {max} runs'**
  String embassyAgrRuns(int used, int max);

  /// No description provided for @embassyAgrUntil.
  ///
  /// In en, this message translates to:
  /// **'until {date}'**
  String embassyAgrUntil(String date);

  /// No description provided for @embassyAgrSuspended.
  ///
  /// In en, this message translates to:
  /// **'Suspended'**
  String get embassyAgrSuspended;

  /// No description provided for @embassyAgrDetailTitle.
  ///
  /// In en, this message translates to:
  /// **'Agreement'**
  String get embassyAgrDetailTitle;

  /// No description provided for @embassyAgrCounterparty.
  ///
  /// In en, this message translates to:
  /// **'Other party'**
  String get embassyAgrCounterparty;

  /// No description provided for @embassyAgrTemplate.
  ///
  /// In en, this message translates to:
  /// **'Report template'**
  String get embassyAgrTemplate;

  /// No description provided for @embassyAgrTermsHash.
  ///
  /// In en, this message translates to:
  /// **'Terms hash'**
  String get embassyAgrTermsHash;

  /// No description provided for @embassyAgrTermsVerified.
  ///
  /// In en, this message translates to:
  /// **'The terms match their hash (checked on this device).'**
  String get embassyAgrTermsVerified;

  /// No description provided for @embassyAgrTermsNotVerified.
  ///
  /// In en, this message translates to:
  /// **'The terms do not match their hash. Do not sign anything for this agreement.'**
  String get embassyAgrTermsNotVerified;

  /// No description provided for @embassyAgrSchedule.
  ///
  /// In en, this message translates to:
  /// **'Schedule'**
  String get embassyAgrSchedule;

  /// No description provided for @embassyAgrRunsLabel.
  ///
  /// In en, this message translates to:
  /// **'Runs'**
  String get embassyAgrRunsLabel;

  /// No description provided for @embassyAgrConditions.
  ///
  /// In en, this message translates to:
  /// **'Conditions'**
  String get embassyAgrConditions;

  /// No description provided for @embassyAgrChain.
  ///
  /// In en, this message translates to:
  /// **'On chain'**
  String get embassyAgrChain;

  /// No description provided for @embassyAgrTx.
  ///
  /// In en, this message translates to:
  /// **'Transaction'**
  String get embassyAgrTx;

  /// No description provided for @embassyAgrFeasibility.
  ///
  /// In en, this message translates to:
  /// **'What this node cannot do yet'**
  String get embassyAgrFeasibility;

  /// No description provided for @embassyAgrFeasibilityOk.
  ///
  /// In en, this message translates to:
  /// **'This node can do everything the terms ask.'**
  String get embassyAgrFeasibilityOk;

  /// No description provided for @embassyAgrMismatch.
  ///
  /// In en, this message translates to:
  /// **'These terms differ from the proposal on chain: {reason}'**
  String embassyAgrMismatch(String reason);

  /// No description provided for @embassyAgrChangeRequested.
  ///
  /// In en, this message translates to:
  /// **'The provider asked for changes: {note}'**
  String embassyAgrChangeRequested(String note);

  /// No description provided for @embassyAgrCancelPending.
  ///
  /// In en, this message translates to:
  /// **'Cancellation requested by {who}. Unless the other side also asks, the request lapses on {date}.'**
  String embassyAgrCancelPending(String who, String date);

  /// No description provided for @embassyAgrDecide.
  ///
  /// In en, this message translates to:
  /// **'Decision'**
  String get embassyAgrDecide;

  /// No description provided for @embassyAgrAccept.
  ///
  /// In en, this message translates to:
  /// **'Accept'**
  String get embassyAgrAccept;

  /// No description provided for @embassyAgrReject.
  ///
  /// In en, this message translates to:
  /// **'Reject'**
  String get embassyAgrReject;

  /// No description provided for @embassyAgrChange.
  ///
  /// In en, this message translates to:
  /// **'Ask for changes'**
  String get embassyAgrChange;

  /// No description provided for @embassyAgrWithdraw.
  ///
  /// In en, this message translates to:
  /// **'Withdraw'**
  String get embassyAgrWithdraw;

  /// No description provided for @embassyAgrRequestCancel.
  ///
  /// In en, this message translates to:
  /// **'Request cancellation'**
  String get embassyAgrRequestCancel;

  /// No description provided for @embassyAgrReason.
  ///
  /// In en, this message translates to:
  /// **'Reason (optional)'**
  String get embassyAgrReason;

  /// No description provided for @embassyAgrChangeNote.
  ///
  /// In en, this message translates to:
  /// **'Reason, or what you would accept'**
  String get embassyAgrChangeNote;

  /// No description provided for @embassyAgrDecisionSent.
  ///
  /// In en, this message translates to:
  /// **'Decision recorded.'**
  String get embassyAgrDecisionSent;

  /// No description provided for @embassyAgrSignDecision.
  ///
  /// In en, this message translates to:
  /// **'Decision'**
  String get embassyAgrSignDecision;

  /// No description provided for @embassyAgrSignAgreement.
  ///
  /// In en, this message translates to:
  /// **'Agreement'**
  String get embassyAgrSignAgreement;

  /// No description provided for @embassyAgrSignProvider.
  ///
  /// In en, this message translates to:
  /// **'Provider'**
  String get embassyAgrSignProvider;

  /// No description provided for @embassyAgrSignMaxRuns.
  ///
  /// In en, this message translates to:
  /// **'Maximum runs'**
  String get embassyAgrSignMaxRuns;

  /// No description provided for @embassyAgrSignValidUntil.
  ///
  /// In en, this message translates to:
  /// **'Valid until'**
  String get embassyAgrSignValidUntil;

  /// No description provided for @embassyCheckTermsHash.
  ///
  /// In en, this message translates to:
  /// **'The terms hash is the hash of these terms'**
  String get embassyCheckTermsHash;

  /// No description provided for @embassyCheckSignedTerms.
  ///
  /// In en, this message translates to:
  /// **'The message to sign names these terms'**
  String get embassyCheckSignedTerms;

  /// No description provided for @embassyCheckTemplate.
  ///
  /// In en, this message translates to:
  /// **'The message to sign names this template'**
  String get embassyCheckTemplate;

  /// No description provided for @embassyCheckProvider.
  ///
  /// In en, this message translates to:
  /// **'The message to sign names this provider'**
  String get embassyCheckProvider;

  /// No description provided for @embassyCheckMaxRuns.
  ///
  /// In en, this message translates to:
  /// **'The message to sign has this run limit'**
  String get embassyCheckMaxRuns;

  /// No description provided for @embassyCheckValidUntil.
  ///
  /// In en, this message translates to:
  /// **'The message to sign has this end date'**
  String get embassyCheckValidUntil;

  /// No description provided for @embassyCheckDigest.
  ///
  /// In en, this message translates to:
  /// **'The digest matches the node\'s'**
  String get embassyCheckDigest;

  /// No description provided for @embassyCondNoPii.
  ///
  /// In en, this message translates to:
  /// **'No personal data'**
  String get embassyCondNoPii;

  /// No description provided for @embassyCondLocalLlm.
  ///
  /// In en, this message translates to:
  /// **'Local model only'**
  String get embassyCondLocalLlm;

  /// No description provided for @embassyCondCloud.
  ///
  /// In en, this message translates to:
  /// **'Cloud model allowed'**
  String get embassyCondCloud;

  /// No description provided for @embassyCondHuman.
  ///
  /// In en, this message translates to:
  /// **'An Officer approves each report'**
  String get embassyCondHuman;

  /// No description provided for @embassyCondMaxBytes.
  ///
  /// In en, this message translates to:
  /// **'Largest report (bytes)'**
  String get embassyCondMaxBytes;

  /// No description provided for @embassyCondForbidden.
  ///
  /// In en, this message translates to:
  /// **'Fields that may not appear (comma separated)'**
  String get embassyCondForbidden;

  /// No description provided for @embassyCondMinGroup.
  ///
  /// In en, this message translates to:
  /// **'Smallest group size'**
  String get embassyCondMinGroup;

  /// No description provided for @embassyCondTools.
  ///
  /// In en, this message translates to:
  /// **'Provider tools the report needs (comma separated)'**
  String get embassyCondTools;

  /// No description provided for @embassyYes.
  ///
  /// In en, this message translates to:
  /// **'Yes'**
  String get embassyYes;

  /// No description provided for @embassyNo.
  ///
  /// In en, this message translates to:
  /// **'No'**
  String get embassyNo;

  /// No description provided for @embassyPeerWallet.
  ///
  /// In en, this message translates to:
  /// **'Node address'**
  String get embassyPeerWallet;

  /// No description provided for @embassyPeerEndpoint.
  ///
  /// In en, this message translates to:
  /// **'Peer endpoint (https://…)'**
  String get embassyPeerEndpoint;

  /// No description provided for @embassyPeerPairThis.
  ///
  /// In en, this message translates to:
  /// **'Pair'**
  String get embassyPeerPairThis;

  /// No description provided for @embassyPeerConfirm.
  ///
  /// In en, this message translates to:
  /// **'Accept'**
  String get embassyPeerConfirm;

  /// No description provided for @embassyPeerDecline.
  ///
  /// In en, this message translates to:
  /// **'Decline'**
  String get embassyPeerDecline;

  /// No description provided for @embassyPeerRevoke.
  ///
  /// In en, this message translates to:
  /// **'Revoke'**
  String get embassyPeerRevoke;

  /// No description provided for @embassyPeerAdd.
  ///
  /// In en, this message translates to:
  /// **'Add partner'**
  String get embassyPeerAdd;

  /// No description provided for @embassyPeerWalletInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter a node address: 0x and 40 characters.'**
  String get embassyPeerWalletInvalid;

  /// No description provided for @embassyPeerNoAgreements.
  ///
  /// In en, this message translates to:
  /// **'No agreements'**
  String get embassyPeerNoAgreements;

  /// No description provided for @embassyPeerRevokeTitle.
  ///
  /// In en, this message translates to:
  /// **'Revoke {name}?'**
  String embassyPeerRevokeTitle(String name);

  /// No description provided for @embassyPeerRevokeSuspends.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =0{There is no open agreement with this partner.} =1{1 open agreement will be suspended.} other{{count} open agreements will be suspended.}}'**
  String embassyPeerRevokeSuspends(int count);

  /// No description provided for @embassyPeerRevokeSuspendsUnknown.
  ///
  /// In en, this message translates to:
  /// **'Every open agreement with this partner will be suspended.'**
  String get embassyPeerRevokeSuspendsUnknown;

  /// No description provided for @embassyPeerRevokeFinal.
  ///
  /// In en, this message translates to:
  /// **'No reports can run on a suspended agreement, and pairing again does not reopen it.'**
  String get embassyPeerRevokeFinal;

  /// No description provided for @embassyAgrWithPartner.
  ///
  /// In en, this message translates to:
  /// **'Agreements with {name}'**
  String embassyAgrWithPartner(String name);

  /// No description provided for @embassyAgrAllPartners.
  ///
  /// In en, this message translates to:
  /// **'Show all agreements'**
  String get embassyAgrAllPartners;

  /// No description provided for @embassyTechIds.
  ///
  /// In en, this message translates to:
  /// **'Identifiers'**
  String get embassyTechIds;

  /// No description provided for @embassyTechHashes.
  ///
  /// In en, this message translates to:
  /// **'Hashes'**
  String get embassyTechHashes;

  /// No description provided for @embassyTechHashesMatch.
  ///
  /// In en, this message translates to:
  /// **'The hashes match'**
  String get embassyTechHashesMatch;

  /// No description provided for @embassyTechHashesDiffer.
  ///
  /// In en, this message translates to:
  /// **'The hashes do not match'**
  String get embassyTechHashesDiffer;

  /// No description provided for @embassyTechTransactions.
  ///
  /// In en, this message translates to:
  /// **'Chain transactions'**
  String get embassyTechTransactions;

  /// No description provided for @embassyPeerEmpty.
  ///
  /// In en, this message translates to:
  /// **'No partner nodes yet.'**
  String get embassyPeerEmpty;

  /// No description provided for @embassyPeerAwaiting.
  ///
  /// In en, this message translates to:
  /// **'waiting for you'**
  String get embassyPeerAwaiting;

  /// No description provided for @embassyPeerDirectory.
  ///
  /// In en, this message translates to:
  /// **'Registry directory'**
  String get embassyPeerDirectory;

  /// No description provided for @embassyPeerDirectoryStale.
  ///
  /// In en, this message translates to:
  /// **'The directory is {seconds} s behind the chain. New pairings wait until it catches up.'**
  String embassyPeerDirectoryStale(int seconds);

  /// No description provided for @embassyPeerSelf.
  ///
  /// In en, this message translates to:
  /// **'this node'**
  String get embassyPeerSelf;

  /// No description provided for @embassyPeerCompromised.
  ///
  /// In en, this message translates to:
  /// **'key compromised'**
  String get embassyPeerCompromised;

  /// No description provided for @embassyPeerFrozen.
  ///
  /// In en, this message translates to:
  /// **'frozen'**
  String get embassyPeerFrozen;

  /// No description provided for @embassyPeerTrustPending.
  ///
  /// In en, this message translates to:
  /// **'Pending'**
  String get embassyPeerTrustPending;

  /// No description provided for @embassyPeerTrustTrusted.
  ///
  /// In en, this message translates to:
  /// **'Trusted'**
  String get embassyPeerTrustTrusted;

  /// No description provided for @embassyPeerTrustRevoked.
  ///
  /// In en, this message translates to:
  /// **'Revoked'**
  String get embassyPeerTrustRevoked;

  /// No description provided for @embassyPeerTrustRejected.
  ///
  /// In en, this message translates to:
  /// **'Declined'**
  String get embassyPeerTrustRejected;

  /// No description provided for @embassyProposeStepTemplate.
  ///
  /// In en, this message translates to:
  /// **'Provider'**
  String get embassyProposeStepTemplate;

  /// No description provided for @embassyProposeStepTerms.
  ///
  /// In en, this message translates to:
  /// **'Terms'**
  String get embassyProposeStepTerms;

  /// No description provided for @embassyProposeStepReview.
  ///
  /// In en, this message translates to:
  /// **'Review'**
  String get embassyProposeStepReview;

  /// No description provided for @embassyProposeStepSign.
  ///
  /// In en, this message translates to:
  /// **'Sign'**
  String get embassyProposeStepSign;

  /// No description provided for @embassyProposeProvider.
  ///
  /// In en, this message translates to:
  /// **'Provider node'**
  String get embassyProposeProvider;

  /// No description provided for @embassyProposeNoPeers.
  ///
  /// In en, this message translates to:
  /// **'Pair with a node before proposing an agreement.'**
  String get embassyProposeNoPeers;

  /// No description provided for @embassyProposeTemplate.
  ///
  /// In en, this message translates to:
  /// **'Report template'**
  String get embassyProposeTemplate;

  /// No description provided for @embassyProposeNoTemplates.
  ///
  /// In en, this message translates to:
  /// **'Create a report template first.'**
  String get embassyProposeNoTemplates;

  /// No description provided for @embassyProposeHashUnverified.
  ///
  /// In en, this message translates to:
  /// **'This template\'s hash does not match its definition. Pick another version.'**
  String get embassyProposeHashUnverified;

  /// No description provided for @embassyProposeValidDays.
  ///
  /// In en, this message translates to:
  /// **'Valid for (days)'**
  String get embassyProposeValidDays;

  /// No description provided for @embassyProposeMaxRuns.
  ///
  /// In en, this message translates to:
  /// **'Maximum runs'**
  String get embassyProposeMaxRuns;

  /// No description provided for @embassyProposeSchedule.
  ///
  /// In en, this message translates to:
  /// **'Schedule (cron, optional)'**
  String get embassyProposeSchedule;

  /// No description provided for @embassyProposeNext.
  ///
  /// In en, this message translates to:
  /// **'Next'**
  String get embassyProposeNext;

  /// No description provided for @embassyProposeBack.
  ///
  /// In en, this message translates to:
  /// **'Back'**
  String get embassyProposeBack;

  /// No description provided for @embassyProposeBuild.
  ///
  /// In en, this message translates to:
  /// **'Prepare the proposal'**
  String get embassyProposeBuild;

  /// No description provided for @embassyProposeSign.
  ///
  /// In en, this message translates to:
  /// **'Sign and propose'**
  String get embassyProposeSign;

  /// No description provided for @embassyProposeChecksFailed.
  ///
  /// In en, this message translates to:
  /// **'A check failed, so signing is off. Go back and prepare the proposal again.'**
  String get embassyProposeChecksFailed;

  /// No description provided for @embassyProposeInvalid.
  ///
  /// In en, this message translates to:
  /// **'Choose a provider and a template, and enter a positive number of days and runs.'**
  String get embassyProposeInvalid;

  /// No description provided for @embassyTplNew.
  ///
  /// In en, this message translates to:
  /// **'New template'**
  String get embassyTplNew;

  /// No description provided for @embassyTplEmpty.
  ///
  /// In en, this message translates to:
  /// **'No report templates yet.'**
  String get embassyTplEmpty;

  /// No description provided for @embassyTplId.
  ///
  /// In en, this message translates to:
  /// **'Template id'**
  String get embassyTplId;

  /// No description provided for @embassyTplName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get embassyTplName;

  /// No description provided for @embassyTplPurpose.
  ///
  /// In en, this message translates to:
  /// **'Purpose (optional)'**
  String get embassyTplPurpose;

  /// No description provided for @embassyTplFormat.
  ///
  /// In en, this message translates to:
  /// **'Format'**
  String get embassyTplFormat;

  /// No description provided for @embassyTplMaxBytes.
  ///
  /// In en, this message translates to:
  /// **'Largest report (bytes)'**
  String get embassyTplMaxBytes;

  /// No description provided for @embassyTplSchema.
  ///
  /// In en, this message translates to:
  /// **'JSON Schema (draft 2020-12)'**
  String get embassyTplSchema;

  /// No description provided for @embassyTplCsvColumns.
  ///
  /// In en, this message translates to:
  /// **'CSV columns, one per line as name:type; end the type with * for a required column'**
  String get embassyTplCsvColumns;

  /// No description provided for @embassyTplExample.
  ///
  /// In en, this message translates to:
  /// **'Example report (checked against the template, not stored)'**
  String get embassyTplExample;

  /// No description provided for @embassyTplSave.
  ///
  /// In en, this message translates to:
  /// **'Save version'**
  String get embassyTplSave;

  /// No description provided for @embassyTplNewVersion.
  ///
  /// In en, this message translates to:
  /// **'New version'**
  String get embassyTplNewVersion;

  /// No description provided for @embassyTplVersion.
  ///
  /// In en, this message translates to:
  /// **'v{version}'**
  String embassyTplVersion(int version);

  /// No description provided for @embassyTplHashOk.
  ///
  /// In en, this message translates to:
  /// **'Hash checked'**
  String get embassyTplHashOk;

  /// No description provided for @embassyTplHashBad.
  ///
  /// In en, this message translates to:
  /// **'Hash mismatch'**
  String get embassyTplHashBad;

  /// No description provided for @embassyTplBadJson.
  ///
  /// In en, this message translates to:
  /// **'The schema or example is not valid JSON.'**
  String get embassyTplBadJson;

  /// No description provided for @embassyTplFromFile.
  ///
  /// In en, this message translates to:
  /// **'Fill from CSV or Excel'**
  String get embassyTplFromFile;

  /// No description provided for @embassyTplFromFileHint.
  ///
  /// In en, this message translates to:
  /// **'Only the columns are read; the rows are not stored.'**
  String get embassyTplFromFileHint;

  /// No description provided for @embassyTplFileTooLarge.
  ///
  /// In en, this message translates to:
  /// **'The file is larger than 5 MB. A few example rows are enough.'**
  String get embassyTplFileTooLarge;

  /// No description provided for @embassyTplFileRead.
  ///
  /// In en, this message translates to:
  /// **'{file}: {columns} columns read from {rows} rows'**
  String embassyTplFileRead(String file, int columns, int rows);

  /// No description provided for @embassyTplSheet.
  ///
  /// In en, this message translates to:
  /// **'Sheet'**
  String get embassyTplSheet;

  /// No description provided for @embassyTplHeaderRow.
  ///
  /// In en, this message translates to:
  /// **'Header row'**
  String get embassyTplHeaderRow;

  /// No description provided for @embassyTplColumns.
  ///
  /// In en, this message translates to:
  /// **'Columns'**
  String get embassyTplColumns;

  /// No description provided for @embassyTplColumnName.
  ///
  /// In en, this message translates to:
  /// **'Column name'**
  String get embassyTplColumnName;

  /// No description provided for @embassyTplEditAsText.
  ///
  /// In en, this message translates to:
  /// **'Edit as text'**
  String get embassyTplEditAsText;

  /// No description provided for @embassyTplEditAsList.
  ///
  /// In en, this message translates to:
  /// **'Edit as list'**
  String get embassyTplEditAsList;

  /// No description provided for @embassyTplDuplicateColumn.
  ///
  /// In en, this message translates to:
  /// **'Two columns have the same name. Give each its own.'**
  String get embassyTplDuplicateColumn;

  /// No description provided for @embassyTplAddColumn.
  ///
  /// In en, this message translates to:
  /// **'Add column'**
  String get embassyTplAddColumn;

  /// No description provided for @embassyTplRemoveColumn.
  ///
  /// In en, this message translates to:
  /// **'Remove column'**
  String get embassyTplRemoveColumn;

  /// No description provided for @embassyTplRequired.
  ///
  /// In en, this message translates to:
  /// **'Required'**
  String get embassyTplRequired;

  /// No description provided for @embassyTplTypeText.
  ///
  /// In en, this message translates to:
  /// **'Text'**
  String get embassyTplTypeText;

  /// No description provided for @embassyTplTypeInt.
  ///
  /// In en, this message translates to:
  /// **'Whole number'**
  String get embassyTplTypeInt;

  /// No description provided for @embassyTplTypeNumber.
  ///
  /// In en, this message translates to:
  /// **'Number (1.5)'**
  String get embassyTplTypeNumber;

  /// No description provided for @embassyTplTypeDecimal.
  ///
  /// In en, this message translates to:
  /// **'Number (1,5)'**
  String get embassyTplTypeDecimal;

  /// No description provided for @embassyTplTypeDate.
  ///
  /// In en, this message translates to:
  /// **'Date (YYYY-MM-DD)'**
  String get embassyTplTypeDate;

  /// No description provided for @embassyTplTypeBool.
  ///
  /// In en, this message translates to:
  /// **'True or false'**
  String get embassyTplTypeBool;

  /// No description provided for @embassyTplSample.
  ///
  /// In en, this message translates to:
  /// **'Example: {value}'**
  String embassyTplSample(String value);

  /// No description provided for @embassyTplSeparators.
  ///
  /// In en, this message translates to:
  /// **'Delimiter: {delimiter}   Decimal separator: {decimal}'**
  String embassyTplSeparators(String delimiter, String decimal);

  /// No description provided for @embassyTplTab.
  ///
  /// In en, this message translates to:
  /// **'tab'**
  String get embassyTplTab;

  /// No description provided for @embassyTplNoteCode.
  ///
  /// In en, this message translates to:
  /// **'Digits with a leading zero or too many digits; kept as text.'**
  String get embassyTplNoteCode;

  /// No description provided for @embassyTplNoteDateFormat.
  ///
  /// In en, this message translates to:
  /// **'The report will write these dates as YYYY-MM-DD.'**
  String get embassyTplNoteDateFormat;

  /// No description provided for @embassyTplNoteDateTime.
  ///
  /// In en, this message translates to:
  /// **'Dates carry a time, so text was chosen.'**
  String get embassyTplNoteDateTime;

  /// No description provided for @embassyTplNoteBoolWords.
  ///
  /// In en, this message translates to:
  /// **'The report will write true or false instead of yes or no.'**
  String get embassyTplNoteBoolWords;

  /// No description provided for @embassyTplNoteEmpty.
  ///
  /// In en, this message translates to:
  /// **'No row has a value here. Check the type.'**
  String get embassyTplNoteEmpty;

  /// No description provided for @embassyTplNoteMixed.
  ///
  /// In en, this message translates to:
  /// **'The values are of different kinds, so text was chosen.'**
  String get embassyTplNoteMixed;

  /// No description provided for @embassyTplNoteAmbiguous.
  ///
  /// In en, this message translates to:
  /// **'A value like 1.234 or 1,234 can be read two ways. Check the type.'**
  String get embassyTplNoteAmbiguous;

  /// No description provided for @embassyTplNoteUnnamed.
  ///
  /// In en, this message translates to:
  /// **'The header cell was empty. Give the column a name.'**
  String get embassyTplNoteUnnamed;

  /// No description provided for @embassyTplNoteDuplicate.
  ///
  /// In en, this message translates to:
  /// **'The same name was used before, so a number was added.'**
  String get embassyTplNoteDuplicate;

  /// No description provided for @embassyTplNotePersonal.
  ///
  /// In en, this message translates to:
  /// **'The values look like personal data. Remove the column if the partner does not need it.'**
  String get embassyTplNotePersonal;

  /// No description provided for @embassyTplNoteTotalRow.
  ///
  /// In en, this message translates to:
  /// **'Total or remark rows at the end were left out.'**
  String get embassyTplNoteTotalRow;

  /// No description provided for @embassyTplNoteNoRows.
  ///
  /// In en, this message translates to:
  /// **'There are no rows under the header. Check the types.'**
  String get embassyTplNoteNoRows;

  /// No description provided for @embassyTplNoteHeader.
  ///
  /// In en, this message translates to:
  /// **'The header row could not be told for certain. Check it.'**
  String get embassyTplNoteHeader;

  /// No description provided for @embassyTplNoteTwoHeader.
  ///
  /// In en, this message translates to:
  /// **'Two header rows were joined.'**
  String get embassyTplNoteTwoHeader;

  /// No description provided for @embassyRunStateRunning.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get embassyRunStateRunning;

  /// No description provided for @embassyRunStatePending.
  ///
  /// In en, this message translates to:
  /// **'Waiting for approval'**
  String get embassyRunStatePending;

  /// No description provided for @embassyRunStateApproved.
  ///
  /// In en, this message translates to:
  /// **'Approved'**
  String get embassyRunStateApproved;

  /// No description provided for @embassyRunStateDelivering.
  ///
  /// In en, this message translates to:
  /// **'Delivering'**
  String get embassyRunStateDelivering;

  /// No description provided for @embassyRunStateDelivered.
  ///
  /// In en, this message translates to:
  /// **'Delivered'**
  String get embassyRunStateDelivered;

  /// No description provided for @embassyRunStateRejected.
  ///
  /// In en, this message translates to:
  /// **'Rejected'**
  String get embassyRunStateRejected;

  /// No description provided for @embassyRunStateFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get embassyRunStateFailed;

  /// No description provided for @embassyRunStateDryRun.
  ///
  /// In en, this message translates to:
  /// **'Dry run'**
  String get embassyRunStateDryRun;

  /// No description provided for @embassyRunFailInterrupted.
  ///
  /// In en, this message translates to:
  /// **'The node restarted during the run.'**
  String get embassyRunFailInterrupted;

  /// No description provided for @embassyRunFailToolErrors.
  ///
  /// In en, this message translates to:
  /// **'Three tool calls in a row failed.'**
  String get embassyRunFailToolErrors;

  /// No description provided for @embassyRunFailTurnTimeout.
  ///
  /// In en, this message translates to:
  /// **'A model turn timed out twice.'**
  String get embassyRunFailTurnTimeout;

  /// No description provided for @embassyRunFailModel.
  ///
  /// In en, this message translates to:
  /// **'The model call failed.'**
  String get embassyRunFailModel;

  /// No description provided for @embassyRunFailSchema.
  ///
  /// In en, this message translates to:
  /// **'The report did not fit the template, even after one repair.'**
  String get embassyRunFailSchema;

  /// No description provided for @embassyRunFailEgress.
  ///
  /// In en, this message translates to:
  /// **'The report broke the agreement\'s data rules, even after one repair.'**
  String get embassyRunFailEgress;

  /// No description provided for @embassyRunFailTools.
  ///
  /// In en, this message translates to:
  /// **'The node could not read the tool list.'**
  String get embassyRunFailTools;

  /// No description provided for @embassyRunFailNoToolCall.
  ///
  /// In en, this message translates to:
  /// **'The agent finished without calling any allowed tool, so its report was not trusted.'**
  String get embassyRunFailNoToolCall;

  /// No description provided for @embassyRunFailSandbox.
  ///
  /// In en, this message translates to:
  /// **'The report document could not be written in the sandbox, so the run was stopped.'**
  String get embassyRunFailSandbox;

  /// No description provided for @embassyRunAssignment.
  ///
  /// In en, this message translates to:
  /// **'Assignment {id}'**
  String embassyRunAssignment(int id);

  /// No description provided for @embassyRunToolCalls.
  ///
  /// In en, this message translates to:
  /// **'{count} tool calls'**
  String embassyRunToolCalls(int count);

  /// No description provided for @embassyRunNoCalls.
  ///
  /// In en, this message translates to:
  /// **'No tool calls.'**
  String get embassyRunNoCalls;

  /// No description provided for @embassyRunCallBytes.
  ///
  /// In en, this message translates to:
  /// **'{args} B in, {result} B out'**
  String embassyRunCallBytes(int args, int result);

  /// No description provided for @embassyRunCallMs.
  ///
  /// In en, this message translates to:
  /// **'{ms} ms'**
  String embassyRunCallMs(int ms);

  /// No description provided for @embassyRunCallError.
  ///
  /// In en, this message translates to:
  /// **'error'**
  String get embassyRunCallError;

  /// No description provided for @embassyRunViolation.
  ///
  /// In en, this message translates to:
  /// **'{kind} at {path}'**
  String embassyRunViolation(String kind, String path);

  /// No description provided for @embassyRunEmpty.
  ///
  /// In en, this message translates to:
  /// **'No runs yet.'**
  String get embassyRunEmpty;

  /// No description provided for @embassyRunDisabled.
  ///
  /// In en, this message translates to:
  /// **'Local execution is disabled on this node'**
  String get embassyRunDisabled;

  /// No description provided for @embassyRunRequester.
  ///
  /// In en, this message translates to:
  /// **'This node requests reports from other nodes. Runs take place on the provider node.'**
  String get embassyRunRequester;

  /// No description provided for @embassyRunDeliveryHint.
  ///
  /// In en, this message translates to:
  /// **'Track incoming reports in Delivery.'**
  String get embassyRunDeliveryHint;

  /// No description provided for @embassyRunViewDelivery.
  ///
  /// In en, this message translates to:
  /// **'View deliveries'**
  String get embassyRunViewDelivery;

  /// No description provided for @embassyRunDetails.
  ///
  /// In en, this message translates to:
  /// **'Run'**
  String get embassyRunDetails;

  /// No description provided for @embassyRunModel.
  ///
  /// In en, this message translates to:
  /// **'Model'**
  String get embassyRunModel;

  /// No description provided for @embassyRunStarted.
  ///
  /// In en, this message translates to:
  /// **'Started'**
  String get embassyRunStarted;

  /// No description provided for @embassyRunFinished.
  ///
  /// In en, this message translates to:
  /// **'Finished'**
  String get embassyRunFinished;

  /// No description provided for @embassyRunRerunOf.
  ///
  /// In en, this message translates to:
  /// **'Rerun of'**
  String get embassyRunRerunOf;

  /// No description provided for @embassyRunContentHash.
  ///
  /// In en, this message translates to:
  /// **'Content hash'**
  String get embassyRunContentHash;

  /// No description provided for @embassyRunTraceDigest.
  ///
  /// In en, this message translates to:
  /// **'Trace digest'**
  String get embassyRunTraceDigest;

  /// No description provided for @embassyRunPromptHash.
  ///
  /// In en, this message translates to:
  /// **'Prompt hash'**
  String get embassyRunPromptHash;

  /// No description provided for @embassyRunSummary.
  ///
  /// In en, this message translates to:
  /// **'Summary'**
  String get embassyRunSummary;

  /// No description provided for @embassyRunTrace.
  ///
  /// In en, this message translates to:
  /// **'Tool calls (digests only)'**
  String get embassyRunTrace;

  /// No description provided for @embassyBindTitleSection.
  ///
  /// In en, this message translates to:
  /// **'Agent for this agreement'**
  String get embassyBindTitleSection;

  /// No description provided for @embassyBindNoTools.
  ///
  /// In en, this message translates to:
  /// **'No tool here is open to agents. Allow at least one on the Tools page.'**
  String get embassyBindNoTools;

  /// No description provided for @embassyBindMaxTurns.
  ///
  /// In en, this message translates to:
  /// **'Turn limit'**
  String get embassyBindMaxTurns;

  /// No description provided for @embassyBindCron.
  ///
  /// In en, this message translates to:
  /// **'Schedule (cron, optional)'**
  String get embassyBindCron;

  /// No description provided for @embassyBindTitle.
  ///
  /// In en, this message translates to:
  /// **'Title (optional)'**
  String get embassyBindTitle;

  /// No description provided for @embassyBindCta.
  ///
  /// In en, this message translates to:
  /// **'Bind and dry run'**
  String get embassyBindCta;

  /// No description provided for @embassyBindDryRunPassed.
  ///
  /// In en, this message translates to:
  /// **'The dry run passed. Real runs are enabled.'**
  String get embassyBindDryRunPassed;

  /// No description provided for @embassyBindDryRunFailed.
  ///
  /// In en, this message translates to:
  /// **'The dry run did not pass, so real runs stay off. Fix the cause and dry run again.'**
  String get embassyBindDryRunFailed;

  /// No description provided for @embassyBindRunNow.
  ///
  /// In en, this message translates to:
  /// **'Run now'**
  String get embassyBindRunNow;

  /// No description provided for @embassyBindDryRunAgain.
  ///
  /// In en, this message translates to:
  /// **'Dry run again'**
  String get embassyBindDryRunAgain;

  /// No description provided for @embassyBindSeeRuns.
  ///
  /// In en, this message translates to:
  /// **'See runs'**
  String get embassyBindSeeRuns;

  /// No description provided for @embassyBindRunStarted.
  ///
  /// In en, this message translates to:
  /// **'The run started. Its report appears under Runs when it finishes.'**
  String get embassyBindRunStarted;

  /// No description provided for @paginationLabel.
  ///
  /// In en, this message translates to:
  /// **'Pagination'**
  String get paginationLabel;

  /// No description provided for @paginationPrevious.
  ///
  /// In en, this message translates to:
  /// **'Previous page'**
  String get paginationPrevious;

  /// No description provided for @paginationNext.
  ///
  /// In en, this message translates to:
  /// **'Next page'**
  String get paginationNext;

  /// No description provided for @paginationPage.
  ///
  /// In en, this message translates to:
  /// **'Page {page}'**
  String paginationPage(int page);

  /// No description provided for @paginationPageOf.
  ///
  /// In en, this message translates to:
  /// **'{page} / {pages}'**
  String paginationPageOf(int page, int pages);

  /// No description provided for @paginationRange.
  ///
  /// In en, this message translates to:
  /// **'{from}–{to} of {total}'**
  String paginationRange(int from, int to, int total);

  /// No description provided for @embassyEventNodeRegistered.
  ///
  /// In en, this message translates to:
  /// **'Node registered'**
  String get embassyEventNodeRegistered;

  /// No description provided for @embassyEventNodeUpdated.
  ///
  /// In en, this message translates to:
  /// **'Node updated'**
  String get embassyEventNodeUpdated;

  /// No description provided for @embassyEventNodeSettingsUpdated.
  ///
  /// In en, this message translates to:
  /// **'Node settings updated'**
  String get embassyEventNodeSettingsUpdated;

  /// No description provided for @embassyEventNodeShutdown.
  ///
  /// In en, this message translates to:
  /// **'Node shut down'**
  String get embassyEventNodeShutdown;

  /// No description provided for @embassyEventOfficerChangeProposed.
  ///
  /// In en, this message translates to:
  /// **'Officer change proposed'**
  String get embassyEventOfficerChangeProposed;

  /// No description provided for @embassyEventOfficerChangeSubmitted.
  ///
  /// In en, this message translates to:
  /// **'Officer change submitted'**
  String get embassyEventOfficerChangeSubmitted;

  /// No description provided for @embassyEventOfficerProposalCancelled.
  ///
  /// In en, this message translates to:
  /// **'Officer proposal cancelled'**
  String get embassyEventOfficerProposalCancelled;

  /// No description provided for @embassyEventOfficerSet.
  ///
  /// In en, this message translates to:
  /// **'Officer role updated'**
  String get embassyEventOfficerSet;

  /// No description provided for @embassyEventNodeFreezeSubmitted.
  ///
  /// In en, this message translates to:
  /// **'Freeze request submitted'**
  String get embassyEventNodeFreezeSubmitted;

  /// No description provided for @embassyEventNodeFrozen.
  ///
  /// In en, this message translates to:
  /// **'Node frozen'**
  String get embassyEventNodeFrozen;

  /// No description provided for @embassyEventVaultUnlocked.
  ///
  /// In en, this message translates to:
  /// **'Vault unlocked'**
  String get embassyEventVaultUnlocked;

  /// No description provided for @embassyEventRunStarted.
  ///
  /// In en, this message translates to:
  /// **'Run started'**
  String get embassyEventRunStarted;

  /// No description provided for @embassyEventRunTurn.
  ///
  /// In en, this message translates to:
  /// **'Agent ran a step'**
  String get embassyEventRunTurn;

  /// No description provided for @embassyEventRunSkipped.
  ///
  /// In en, this message translates to:
  /// **'Run skipped'**
  String get embassyEventRunSkipped;

  /// No description provided for @embassyEventRunFinished.
  ///
  /// In en, this message translates to:
  /// **'Run finished'**
  String get embassyEventRunFinished;

  /// No description provided for @embassyEventRunFailed.
  ///
  /// In en, this message translates to:
  /// **'Run failed'**
  String get embassyEventRunFailed;

  /// No description provided for @embassyEventReportValidated.
  ///
  /// In en, this message translates to:
  /// **'Report validated'**
  String get embassyEventReportValidated;

  /// No description provided for @embassyEventValidationFailed.
  ///
  /// In en, this message translates to:
  /// **'Validation failed'**
  String get embassyEventValidationFailed;

  /// No description provided for @embassyEventReportPending.
  ///
  /// In en, this message translates to:
  /// **'Report awaiting approval'**
  String get embassyEventReportPending;

  /// No description provided for @embassyEventApprovalReminder.
  ///
  /// In en, this message translates to:
  /// **'Approval reminder'**
  String get embassyEventApprovalReminder;

  /// No description provided for @embassyEventReportVoided.
  ///
  /// In en, this message translates to:
  /// **'Report voided'**
  String get embassyEventReportVoided;

  /// No description provided for @embassyEventReportAnchored.
  ///
  /// In en, this message translates to:
  /// **'Report written to chain'**
  String get embassyEventReportAnchored;

  /// No description provided for @embassyEventDeliveryAttempt.
  ///
  /// In en, this message translates to:
  /// **'Delivery attempted'**
  String get embassyEventDeliveryAttempt;

  /// No description provided for @embassyEventReportDelivered.
  ///
  /// In en, this message translates to:
  /// **'Report delivered'**
  String get embassyEventReportDelivered;

  /// No description provided for @embassyEventDeliveryBlocked.
  ///
  /// In en, this message translates to:
  /// **'Delivery blocked'**
  String get embassyEventDeliveryBlocked;

  /// No description provided for @embassyEventDeliveryDead.
  ///
  /// In en, this message translates to:
  /// **'Delivery attempts exhausted'**
  String get embassyEventDeliveryDead;

  /// No description provided for @embassyEventDeliveryRetryScheduled.
  ///
  /// In en, this message translates to:
  /// **'Delivery retry scheduled'**
  String get embassyEventDeliveryRetryScheduled;

  /// No description provided for @embassyEventOutboxRetried.
  ///
  /// In en, this message translates to:
  /// **'Outgoing message requeued'**
  String get embassyEventOutboxRetried;

  /// No description provided for @embassyEventReportVerified.
  ///
  /// In en, this message translates to:
  /// **'Incoming report verified'**
  String get embassyEventReportVerified;

  /// No description provided for @embassyEventReportDisputed.
  ///
  /// In en, this message translates to:
  /// **'Report disputed'**
  String get embassyEventReportDisputed;

  /// No description provided for @embassyEventReportSchemaViolation.
  ///
  /// In en, this message translates to:
  /// **'Report schema violation'**
  String get embassyEventReportSchemaViolation;

  /// No description provided for @embassyEventAgreementProposed.
  ///
  /// In en, this message translates to:
  /// **'Agreement proposed'**
  String get embassyEventAgreementProposed;

  /// No description provided for @embassyEventAgreementAccepted.
  ///
  /// In en, this message translates to:
  /// **'Agreement accepted'**
  String get embassyEventAgreementAccepted;

  /// No description provided for @embassyEventAgreementRejected.
  ///
  /// In en, this message translates to:
  /// **'Agreement rejected'**
  String get embassyEventAgreementRejected;

  /// No description provided for @embassyEventAgreementCancelled.
  ///
  /// In en, this message translates to:
  /// **'Agreement cancelled'**
  String get embassyEventAgreementCancelled;

  /// No description provided for @embassyEventAgreementExpired.
  ///
  /// In en, this message translates to:
  /// **'Agreement expired'**
  String get embassyEventAgreementExpired;

  /// No description provided for @embassyEventAgreementActivated.
  ///
  /// In en, this message translates to:
  /// **'Agreement activated'**
  String get embassyEventAgreementActivated;

  /// No description provided for @embassyEventAgreementStateChanged.
  ///
  /// In en, this message translates to:
  /// **'Agreement status changed'**
  String get embassyEventAgreementStateChanged;

  /// No description provided for @embassyEventAgreementSuspended.
  ///
  /// In en, this message translates to:
  /// **'Agreement suspended'**
  String get embassyEventAgreementSuspended;

  /// No description provided for @embassyEventAgreementResumed.
  ///
  /// In en, this message translates to:
  /// **'Agreement resumed'**
  String get embassyEventAgreementResumed;

  /// No description provided for @embassyEventAgreementTermsMismatch.
  ///
  /// In en, this message translates to:
  /// **'Agreement terms mismatch'**
  String get embassyEventAgreementTermsMismatch;

  /// No description provided for @embassyEventAgreementChangeRequested.
  ///
  /// In en, this message translates to:
  /// **'Agreement change requested'**
  String get embassyEventAgreementChangeRequested;

  /// No description provided for @embassyEventPeerPairExpired.
  ///
  /// In en, this message translates to:
  /// **'Pairing expired'**
  String get embassyEventPeerPairExpired;

  /// No description provided for @embassyEventPeerPaired.
  ///
  /// In en, this message translates to:
  /// **'Peer paired'**
  String get embassyEventPeerPaired;

  /// No description provided for @embassyEventPeerRejected.
  ///
  /// In en, this message translates to:
  /// **'Peer rejected'**
  String get embassyEventPeerRejected;

  /// No description provided for @embassyEventPeerRevoked.
  ///
  /// In en, this message translates to:
  /// **'Peer access revoked'**
  String get embassyEventPeerRevoked;

  /// No description provided for @embassyEventPeerMessageDelivered.
  ///
  /// In en, this message translates to:
  /// **'Peer message delivered'**
  String get embassyEventPeerMessageDelivered;

  /// No description provided for @embassyEventLinkProposed.
  ///
  /// In en, this message translates to:
  /// **'Tool link proposed'**
  String get embassyEventLinkProposed;

  /// No description provided for @embassyEventLinkCountered.
  ///
  /// In en, this message translates to:
  /// **'Link counteroffer submitted'**
  String get embassyEventLinkCountered;

  /// No description provided for @embassyEventLinkRejected.
  ///
  /// In en, this message translates to:
  /// **'Link rejected'**
  String get embassyEventLinkRejected;

  /// No description provided for @embassyEventLinkActivated.
  ///
  /// In en, this message translates to:
  /// **'Link activated'**
  String get embassyEventLinkActivated;

  /// No description provided for @embassyEventLinkGrantSet.
  ///
  /// In en, this message translates to:
  /// **'Link permission updated'**
  String get embassyEventLinkGrantSet;

  /// No description provided for @embassyEventLinkRevoked.
  ///
  /// In en, this message translates to:
  /// **'Link access revoked'**
  String get embassyEventLinkRevoked;

  /// No description provided for @embassyEventJobCreated.
  ///
  /// In en, this message translates to:
  /// **'Job created'**
  String get embassyEventJobCreated;

  /// No description provided for @embassyEventJobAccepted.
  ///
  /// In en, this message translates to:
  /// **'Job accepted'**
  String get embassyEventJobAccepted;

  /// No description provided for @embassyEventJobRejected.
  ///
  /// In en, this message translates to:
  /// **'Job rejected'**
  String get embassyEventJobRejected;

  /// No description provided for @embassyEventJobCompleted.
  ///
  /// In en, this message translates to:
  /// **'Job completed'**
  String get embassyEventJobCompleted;

  /// No description provided for @embassyEventStatusMessageSent.
  ///
  /// In en, this message translates to:
  /// **'Status message sent'**
  String get embassyEventStatusMessageSent;

  /// No description provided for @embassyApprovedTotal.
  ///
  /// In en, this message translates to:
  /// **'Approved reports · {count}'**
  String embassyApprovedTotal(int count);

  /// No description provided for @embassyRejectedTotal.
  ///
  /// In en, this message translates to:
  /// **'Rejected reports · {count}'**
  String embassyRejectedTotal(int count);

  /// No description provided for @embassyOfficerInbox.
  ///
  /// In en, this message translates to:
  /// **'An Officer decides on a peer\'s tool request before the tool runs.'**
  String get embassyOfficerInbox;

  /// No description provided for @embassyOperatorInbox.
  ///
  /// In en, this message translates to:
  /// **'Review pending jobs and set rules for each peer in Policies.'**
  String get embassyOperatorInbox;

  /// No description provided for @embassyPolicySaved.
  ///
  /// In en, this message translates to:
  /// **'Rule saved.'**
  String get embassyPolicySaved;

  /// No description provided for @embassyPolicyDeleted.
  ///
  /// In en, this message translates to:
  /// **'Rule deleted.'**
  String get embassyPolicyDeleted;

  /// No description provided for @embassyNodeNavApprovals.
  ///
  /// In en, this message translates to:
  /// **'Report approvals'**
  String get embassyNodeNavApprovals;

  /// No description provided for @embassyRunStateAnchoring.
  ///
  /// In en, this message translates to:
  /// **'Writing to chain'**
  String get embassyRunStateAnchoring;

  /// No description provided for @embassyRunStateVoid.
  ///
  /// In en, this message translates to:
  /// **'Void'**
  String get embassyRunStateVoid;

  /// No description provided for @embassyRunStateTampered.
  ///
  /// In en, this message translates to:
  /// **'Tampered'**
  String get embassyRunStateTampered;

  /// No description provided for @embassyAppQueueLede.
  ///
  /// In en, this message translates to:
  /// **'Once an Officer signs, the hash goes on chain and the report is sent.'**
  String get embassyAppQueueLede;

  /// No description provided for @embassyAppQueueCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =0{No pending reports} =1{1 report waiting for approval} other{{count} reports waiting for approval}}'**
  String embassyAppQueueCount(int count);

  /// No description provided for @embassyAppQueueEmpty.
  ///
  /// In en, this message translates to:
  /// **'No reports waiting for approval.'**
  String get embassyAppQueueEmpty;

  /// No description provided for @embassyAppPageStatus.
  ///
  /// In en, this message translates to:
  /// **'Page {page} of {totalPages} ({total} total)'**
  String embassyAppPageStatus(int page, int totalPages, int total);

  /// No description provided for @embassyAppPrevPage.
  ///
  /// In en, this message translates to:
  /// **'Previous'**
  String get embassyAppPrevPage;

  /// No description provided for @embassyAppNextPage.
  ///
  /// In en, this message translates to:
  /// **'Next'**
  String get embassyAppNextPage;

  /// No description provided for @embassyAppRefresh.
  ///
  /// In en, this message translates to:
  /// **'Refresh'**
  String get embassyAppRefresh;

  /// No description provided for @embassyAppOfficerOnly.
  ///
  /// In en, this message translates to:
  /// **'Only an Officer may review raw report content or sign report decisions.'**
  String get embassyAppOfficerOnly;

  /// No description provided for @embassyAppBackToQueue.
  ///
  /// In en, this message translates to:
  /// **'Approval queue'**
  String get embassyAppBackToQueue;

  /// No description provided for @embassyAppVerificationSection.
  ///
  /// In en, this message translates to:
  /// **'Checks'**
  String get embassyAppVerificationSection;

  /// No description provided for @embassyAppSchemaOk.
  ///
  /// In en, this message translates to:
  /// **'Schema valid'**
  String get embassyAppSchemaOk;

  /// No description provided for @embassyAppSchemaFail.
  ///
  /// In en, this message translates to:
  /// **'Schema failed'**
  String get embassyAppSchemaFail;

  /// No description provided for @embassyAppEgressOk.
  ///
  /// In en, this message translates to:
  /// **'Egress clean'**
  String get embassyAppEgressOk;

  /// No description provided for @embassyAppEgressFail.
  ///
  /// In en, this message translates to:
  /// **'Egress violation'**
  String get embassyAppEgressFail;

  /// No description provided for @embassyAppHashOk.
  ///
  /// In en, this message translates to:
  /// **'Report hash checked'**
  String get embassyAppHashOk;

  /// No description provided for @embassyAppHashMismatch.
  ///
  /// In en, this message translates to:
  /// **'Report hash mismatch'**
  String get embassyAppHashMismatch;

  /// No description provided for @embassyAppHashUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Report hash unavailable'**
  String get embassyAppHashUnavailable;

  /// No description provided for @embassyAppContentSection.
  ///
  /// In en, this message translates to:
  /// **'Report content (Officer only)'**
  String get embassyAppContentSection;

  /// No description provided for @embassyAppContentEmpty.
  ///
  /// In en, this message translates to:
  /// **'No raw report content returned.'**
  String get embassyAppContentEmpty;

  /// No description provided for @embassyAppContentMeta.
  ///
  /// In en, this message translates to:
  /// **'{format} · {bytes} B · page {page} / {totalPages}'**
  String embassyAppContentMeta(
      String format, int bytes, int page, int totalPages);

  /// No description provided for @embassyAppCoverageSection.
  ///
  /// In en, this message translates to:
  /// **'Template coverage'**
  String get embassyAppCoverageSection;

  /// No description provided for @embassyAppCoverageSummary.
  ///
  /// In en, this message translates to:
  /// **'{name} v{version} · {covered} / {expected} fields covered'**
  String embassyAppCoverageSummary(
      String name, int version, int covered, int expected);

  /// No description provided for @embassyAppCoverageMissingReq.
  ///
  /// In en, this message translates to:
  /// **'{count} required missing'**
  String embassyAppCoverageMissingReq(int count);

  /// No description provided for @embassyAppCoverageExtra.
  ///
  /// In en, this message translates to:
  /// **'{count} extra'**
  String embassyAppCoverageExtra(int count);

  /// No description provided for @embassyAppCoverageCovered.
  ///
  /// In en, this message translates to:
  /// **'Covered'**
  String get embassyAppCoverageCovered;

  /// No description provided for @embassyAppCoverageMissingRequired.
  ///
  /// In en, this message translates to:
  /// **'Missing (required)'**
  String get embassyAppCoverageMissingRequired;

  /// No description provided for @embassyAppCoverageMissingOptional.
  ///
  /// In en, this message translates to:
  /// **'Missing (optional)'**
  String get embassyAppCoverageMissingOptional;

  /// No description provided for @embassyAppCoverageExtraField.
  ///
  /// In en, this message translates to:
  /// **'Extra'**
  String get embassyAppCoverageExtraField;

  /// No description provided for @embassyAppCoverageNoTemplate.
  ///
  /// In en, this message translates to:
  /// **'Template definition not loaded on this node; coverage diff unavailable.'**
  String get embassyAppCoverageNoTemplate;

  /// No description provided for @embassyAppCoverageParseError.
  ///
  /// In en, this message translates to:
  /// **'Report content could not be parsed against the template format.'**
  String get embassyAppCoverageParseError;

  /// No description provided for @embassyAppReportHashLabel.
  ///
  /// In en, this message translates to:
  /// **'Report hash (contentHash)'**
  String get embassyAppReportHashLabel;

  /// No description provided for @embassyAppOnchainReportId.
  ///
  /// In en, this message translates to:
  /// **'On-chain report id'**
  String get embassyAppOnchainReportId;

  /// No description provided for @embassyAppFormatLabel.
  ///
  /// In en, this message translates to:
  /// **'Format'**
  String get embassyAppFormatLabel;

  /// No description provided for @embassyAppTemplateHashLabel.
  ///
  /// In en, this message translates to:
  /// **'Template hash'**
  String get embassyAppTemplateHashLabel;

  /// No description provided for @embassyAppRerunCountLabel.
  ///
  /// In en, this message translates to:
  /// **'Rerun count'**
  String get embassyAppRerunCountLabel;

  /// No description provided for @embassyAppDecisionByLabel.
  ///
  /// In en, this message translates to:
  /// **'Decided by'**
  String get embassyAppDecisionByLabel;

  /// No description provided for @embassyAppDecisionSection.
  ///
  /// In en, this message translates to:
  /// **'Officer decision'**
  String get embassyAppDecisionSection;

  /// No description provided for @embassyAppReasonLabel.
  ///
  /// In en, this message translates to:
  /// **'Reason (required to reject or rerun)'**
  String get embassyAppReasonLabel;

  /// No description provided for @embassyAppReasonRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter a short reason before rejecting or requesting a rerun.'**
  String get embassyAppReasonRequired;

  /// No description provided for @embassyAppApproveCta.
  ///
  /// In en, this message translates to:
  /// **'Approve'**
  String get embassyAppApproveCta;

  /// No description provided for @embassyAppRejectCta.
  ///
  /// In en, this message translates to:
  /// **'Reject'**
  String get embassyAppRejectCta;

  /// No description provided for @embassyAppRejectRerunCta.
  ///
  /// In en, this message translates to:
  /// **'Reject & rerun'**
  String get embassyAppRejectRerunCta;

  /// No description provided for @embassyAppSignReport.
  ///
  /// In en, this message translates to:
  /// **'Report'**
  String get embassyAppSignReport;

  /// No description provided for @embassyAppSignReportHash.
  ///
  /// In en, this message translates to:
  /// **'Report hash'**
  String get embassyAppSignReportHash;

  /// No description provided for @embassyAppSignReason.
  ///
  /// In en, this message translates to:
  /// **'Reason'**
  String get embassyAppSignReason;

  /// No description provided for @embassyAppApprovedNotice.
  ///
  /// In en, this message translates to:
  /// **'Approval signed. The node writes the report hash to the chain, then delivers the report.'**
  String get embassyAppApprovedNotice;

  /// No description provided for @embassyAppRejectedNotice.
  ///
  /// In en, this message translates to:
  /// **'Report rejected. It will not be delivered.'**
  String get embassyAppRejectedNotice;

  /// No description provided for @embassyAppRerunNotice.
  ///
  /// In en, this message translates to:
  /// **'Report rejected and a new run was queued.'**
  String get embassyAppRerunNotice;

  /// No description provided for @embassyAppViewRerunCta.
  ///
  /// In en, this message translates to:
  /// **'Open new run'**
  String get embassyAppViewRerunCta;

  /// No description provided for @embassyAppTamperWarning.
  ///
  /// In en, this message translates to:
  /// **'Local hash check failed: the report content does not match reportHash. Signing is blocked.'**
  String get embassyAppTamperWarning;

  /// No description provided for @embassyNodeNavDelivery.
  ///
  /// In en, this message translates to:
  /// **'Delivery'**
  String get embassyNodeNavDelivery;

  /// No description provided for @embassyDlvLede.
  ///
  /// In en, this message translates to:
  /// **'Track outbound delivery retries and inspect verified inbound reports on this node.'**
  String get embassyDlvLede;

  /// No description provided for @embassyDlvTabOutbox.
  ///
  /// In en, this message translates to:
  /// **'Outbound queue'**
  String get embassyDlvTabOutbox;

  /// No description provided for @embassyDlvTabInbound.
  ///
  /// In en, this message translates to:
  /// **'Inbound queue'**
  String get embassyDlvTabInbound;

  /// No description provided for @embassyOutboxEmpty.
  ///
  /// In en, this message translates to:
  /// **'No outbound envelopes in the delivery queue.'**
  String get embassyOutboxEmpty;

  /// No description provided for @embassyOutboxFilterStatus.
  ///
  /// In en, this message translates to:
  /// **'Delivery status'**
  String get embassyOutboxFilterStatus;

  /// No description provided for @embassyOutboxStatePending.
  ///
  /// In en, this message translates to:
  /// **'Pending'**
  String get embassyOutboxStatePending;

  /// No description provided for @embassyOutboxStateDelivering.
  ///
  /// In en, this message translates to:
  /// **'Delivering'**
  String get embassyOutboxStateDelivering;

  /// No description provided for @embassyOutboxStateDelivered.
  ///
  /// In en, this message translates to:
  /// **'Delivered'**
  String get embassyOutboxStateDelivered;

  /// No description provided for @embassyOutboxStateDead.
  ///
  /// In en, this message translates to:
  /// **'Dead'**
  String get embassyOutboxStateDead;

  /// No description provided for @embassyOutboxAttempts.
  ///
  /// In en, this message translates to:
  /// **'Attempts {attempts}/{maxAttempts}'**
  String embassyOutboxAttempts(int attempts, int maxAttempts);

  /// No description provided for @embassyOutboxNextAttempt.
  ///
  /// In en, this message translates to:
  /// **'Next retry {when}'**
  String embassyOutboxNextAttempt(String when);

  /// No description provided for @embassyOutboxDueNow.
  ///
  /// In en, this message translates to:
  /// **'Due on next sweep'**
  String get embassyOutboxDueNow;

  /// No description provided for @embassyOutboxRetryCta.
  ///
  /// In en, this message translates to:
  /// **'Retry'**
  String get embassyOutboxRetryCta;

  /// No description provided for @embassyOutboxRetryQueued.
  ///
  /// In en, this message translates to:
  /// **'Envelope re-queued for delivery.'**
  String get embassyOutboxRetryQueued;

  /// No description provided for @embassyOutboxOperatorOnlyRetry.
  ///
  /// In en, this message translates to:
  /// **'Only an Operator can retry dead deliveries.'**
  String get embassyOutboxOperatorOnlyRetry;

  /// No description provided for @embassyOutboxDeadAlert.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 dead envelope needs operator retry} other{{count} dead envelopes need operator retry}}'**
  String embassyOutboxDeadAlert(int count);

  /// No description provided for @embassyOutboxSummary.
  ///
  /// In en, this message translates to:
  /// **'Pending {pending} · Delivering {delivering} · Delivered {delivered} · Dead {dead}'**
  String embassyOutboxSummary(
      int pending, int delivering, int delivered, int dead);

  /// No description provided for @embassyInbEmpty.
  ///
  /// In en, this message translates to:
  /// **'No inbound reports received yet.'**
  String get embassyInbEmpty;

  /// No description provided for @embassyInbFilterStatus.
  ///
  /// In en, this message translates to:
  /// **'Verification status'**
  String get embassyInbFilterStatus;

  /// No description provided for @embassyInbStateVerified.
  ///
  /// In en, this message translates to:
  /// **'Verified'**
  String get embassyInbStateVerified;

  /// No description provided for @embassyInbStateViolations.
  ///
  /// In en, this message translates to:
  /// **'Verified (violations)'**
  String get embassyInbStateViolations;

  /// No description provided for @embassyInbStateDisputed.
  ///
  /// In en, this message translates to:
  /// **'Disputed'**
  String get embassyInbStateDisputed;

  /// No description provided for @embassyInbSender.
  ///
  /// In en, this message translates to:
  /// **'From {sender}'**
  String embassyInbSender(String sender);

  /// No description provided for @embassyInbBackToList.
  ///
  /// In en, this message translates to:
  /// **'Inbound reports'**
  String get embassyInbBackToList;

  /// No description provided for @embassyInbBadgeHashOk.
  ///
  /// In en, this message translates to:
  /// **'On-chain record verified'**
  String get embassyInbBadgeHashOk;

  /// No description provided for @embassyInbBadgeHashMismatch.
  ///
  /// In en, this message translates to:
  /// **'Does not match the on-chain record'**
  String get embassyInbBadgeHashMismatch;

  /// No description provided for @embassyInbBadgeHashPending.
  ///
  /// In en, this message translates to:
  /// **'No on-chain record'**
  String get embassyInbBadgeHashPending;

  /// No description provided for @embassyInbBadgeReceiptOk.
  ///
  /// In en, this message translates to:
  /// **'Receipt confirmed'**
  String get embassyInbBadgeReceiptOk;

  /// No description provided for @embassyInbBadgeManualDispute.
  ///
  /// In en, this message translates to:
  /// **'Manually disputed'**
  String get embassyInbBadgeManualDispute;

  /// No description provided for @embassyInbBadgeDisputed.
  ///
  /// In en, this message translates to:
  /// **'Disputed on chain'**
  String get embassyInbBadgeDisputed;

  /// No description provided for @embassyInbBadgeChainPending.
  ///
  /// In en, this message translates to:
  /// **'Chain settlement pending'**
  String get embassyInbBadgeChainPending;

  /// No description provided for @embassyInbBadgeInLore.
  ///
  /// In en, this message translates to:
  /// **'In local Lore'**
  String get embassyInbBadgeInLore;

  /// No description provided for @embassyInbBadgeNotInLore.
  ///
  /// In en, this message translates to:
  /// **'Not in local Lore'**
  String get embassyInbBadgeNotInLore;

  /// No description provided for @embassyInbDownloadSection.
  ///
  /// In en, this message translates to:
  /// **'Verified report download'**
  String get embassyInbDownloadSection;

  /// No description provided for @embassyExcelOpen.
  ///
  /// In en, this message translates to:
  /// **'Open in Excel'**
  String get embassyExcelOpen;

  /// No description provided for @embassyExcelDownload.
  ///
  /// In en, this message translates to:
  /// **'Download Excel'**
  String get embassyExcelDownload;

  /// No description provided for @embassyExcelOpenFailed.
  ///
  /// In en, this message translates to:
  /// **'The Excel view could not be opened. Your browser may have blocked the new tab.'**
  String get embassyExcelOpenFailed;

  /// No description provided for @embassyInbDownloadCta.
  ///
  /// In en, this message translates to:
  /// **'Download report'**
  String get embassyInbDownloadCta;

  /// No description provided for @embassyInbDownloadReady.
  ///
  /// In en, this message translates to:
  /// **'Downloaded {filename} (verified on this node).'**
  String embassyInbDownloadReady(String filename);

  /// No description provided for @embassyInbDownloadVerifiedOnly.
  ///
  /// In en, this message translates to:
  /// **'Only fully verified reports without schema violations can be downloaded.'**
  String get embassyInbDownloadVerifiedOnly;

  /// No description provided for @embassyInbDownloadOfficerOnly.
  ///
  /// In en, this message translates to:
  /// **'Only an Officer may download raw report content, add reports to local Lore, or file a dispute.'**
  String get embassyInbDownloadOfficerOnly;

  /// No description provided for @embassyInbLoreSection.
  ///
  /// In en, this message translates to:
  /// **'Local Lore'**
  String get embassyInbLoreSection;

  /// No description provided for @embassyInbLoreToggleLabel.
  ///
  /// In en, this message translates to:
  /// **'Add this report to local Lore'**
  String get embassyInbLoreToggleLabel;

  /// No description provided for @embassyInbLoreDataStaysNote.
  ///
  /// In en, this message translates to:
  /// **'Data stays on this node. Adding a report to Lore indexes it only in this node\'s local search store — nothing is sent to the cloud or shared with other nodes.'**
  String get embassyInbLoreDataStaysNote;

  /// No description provided for @embassyInbLoreVerifiedOnly.
  ///
  /// In en, this message translates to:
  /// **'Only fully verified reports can be added to local Lore.'**
  String get embassyInbLoreVerifiedOnly;

  /// No description provided for @embassyInbLoreAgreementDisabled.
  ///
  /// In en, this message translates to:
  /// **'Local Lore is turned off for this agreement. Enable it below first — indexed data still stays strictly on this node.'**
  String get embassyInbLoreAgreementDisabled;

  /// No description provided for @embassyInbLoreOffForAgreement.
  ///
  /// In en, this message translates to:
  /// **'Off for this agreement'**
  String get embassyInbLoreOffForAgreement;

  /// No description provided for @embassyInbLoreStaysHere.
  ///
  /// In en, this message translates to:
  /// **'Data stays on this node.'**
  String get embassyInbLoreStaysHere;

  /// No description provided for @embassyReaderVerification.
  ///
  /// In en, this message translates to:
  /// **'Verification'**
  String get embassyReaderVerification;

  /// No description provided for @embassyReaderFacts.
  ///
  /// In en, this message translates to:
  /// **'Details'**
  String get embassyReaderFacts;

  /// No description provided for @embassyInbLoreEnableAgreementCta.
  ///
  /// In en, this message translates to:
  /// **'Enable local Lore for agreement'**
  String get embassyInbLoreEnableAgreementCta;

  /// No description provided for @embassyInbLoreAgreementEnabledNotice.
  ///
  /// In en, this message translates to:
  /// **'Local Lore enabled for this agreement (data stays on this node).'**
  String get embassyInbLoreAgreementEnabledNotice;

  /// No description provided for @embassyInbLoreAddedNotice.
  ///
  /// In en, this message translates to:
  /// **'Added to local Lore ({chunks} chunks). Data stays on this node.'**
  String embassyInbLoreAddedNotice(int chunks);

  /// No description provided for @embassyInbLoreRemovedNotice.
  ///
  /// In en, this message translates to:
  /// **'Removed from local Lore. The encrypted envelope remains stored on this node.'**
  String get embassyInbLoreRemovedNotice;

  /// No description provided for @embassyInbLoreSearchSection.
  ///
  /// In en, this message translates to:
  /// **'Search local Lore'**
  String get embassyInbLoreSearchSection;

  /// No description provided for @embassyInbLoreSearchLabel.
  ///
  /// In en, this message translates to:
  /// **'Search indexed inbound reports on this node'**
  String get embassyInbLoreSearchLabel;

  /// No description provided for @embassyInbLoreSearchCta.
  ///
  /// In en, this message translates to:
  /// **'Search'**
  String get embassyInbLoreSearchCta;

  /// No description provided for @embassyInbLoreSearchEmpty.
  ///
  /// In en, this message translates to:
  /// **'No local Lore chunks matched this query.'**
  String get embassyInbLoreSearchEmpty;

  /// No description provided for @embassyInbLoreChunkMeta.
  ///
  /// In en, this message translates to:
  /// **'Report {report} · chunk #{chunk}'**
  String embassyInbLoreChunkMeta(String report, int chunk);

  /// No description provided for @embassyInbDisputeSection.
  ///
  /// In en, this message translates to:
  /// **'Dispute'**
  String get embassyInbDisputeSection;

  /// No description provided for @embassyInbDisputeReasonLabel.
  ///
  /// In en, this message translates to:
  /// **'Dispute reason (required)'**
  String get embassyInbDisputeReasonLabel;

  /// No description provided for @embassyInbDisputeReasonRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter a short reason before submitting a dispute.'**
  String get embassyInbDisputeReasonRequired;

  /// No description provided for @embassyInbDisputeCta.
  ///
  /// In en, this message translates to:
  /// **'Dispute report'**
  String get embassyInbDisputeCta;

  /// No description provided for @embassyInbDisputeSignAction.
  ///
  /// In en, this message translates to:
  /// **'Manual dispute'**
  String get embassyInbDisputeSignAction;

  /// No description provided for @embassyInbDisputePendingNotice.
  ///
  /// In en, this message translates to:
  /// **'Manual dispute signed and queued for chain submission ({taskId}).'**
  String embassyInbDisputePendingNotice(String taskId);

  /// No description provided for @embassyInbDisputeConfirmedNotice.
  ///
  /// In en, this message translates to:
  /// **'Dispute confirmed on chain ({txHash}).'**
  String embassyInbDisputeConfirmedNotice(String txHash);

  /// No description provided for @embassyInbDisputeRecordedNotice.
  ///
  /// In en, this message translates to:
  /// **'Dispute recorded for this report.'**
  String get embassyInbDisputeRecordedNotice;

  /// No description provided for @embassyInbDisputeAlreadyFinal.
  ///
  /// In en, this message translates to:
  /// **'This report is already disputed on chain.'**
  String get embassyInbDisputeAlreadyFinal;

  /// No description provided for @embassyInbDisputeCleanInfo.
  ///
  /// In en, this message translates to:
  /// **'This report passed hash and schema checks. Manual disputes are only available for confirmed receipts with schema violations.'**
  String get embassyInbDisputeCleanInfo;

  /// No description provided for @embassyInbDisputeReceiptHint.
  ///
  /// In en, this message translates to:
  /// **'Manual dispute requires a finalized on-chain receipt.'**
  String get embassyInbDisputeReceiptHint;

  /// No description provided for @embassyInbDetailsSection.
  ///
  /// In en, this message translates to:
  /// **'Verification details'**
  String get embassyInbDetailsSection;

  /// No description provided for @embassyInbSenderLabel.
  ///
  /// In en, this message translates to:
  /// **'Provider node'**
  String get embassyInbSenderLabel;

  /// No description provided for @embassyInbReceivedHashLabel.
  ///
  /// In en, this message translates to:
  /// **'Received hash'**
  String get embassyInbReceivedHashLabel;

  /// No description provided for @embassyInbRecomputedHashLabel.
  ///
  /// In en, this message translates to:
  /// **'Recomputed hash'**
  String get embassyInbRecomputedHashLabel;

  /// No description provided for @embassyInbAnchoredHashLabel.
  ///
  /// In en, this message translates to:
  /// **'Hash on chain'**
  String get embassyInbAnchoredHashLabel;

  /// No description provided for @embassyInbReceiptTxLabel.
  ///
  /// In en, this message translates to:
  /// **'Receipt tx'**
  String get embassyInbReceiptTxLabel;

  /// No description provided for @embassyInbDisputeTxLabel.
  ///
  /// In en, this message translates to:
  /// **'Dispute tx'**
  String get embassyInbDisputeTxLabel;

  /// No description provided for @embassyInbManualDisputeTxLabel.
  ///
  /// In en, this message translates to:
  /// **'Manual dispute tx'**
  String get embassyInbManualDisputeTxLabel;

  /// No description provided for @embassyAuditFromDate.
  ///
  /// In en, this message translates to:
  /// **'Start date'**
  String get embassyAuditFromDate;

  /// No description provided for @embassyAuditToDate.
  ///
  /// In en, this message translates to:
  /// **'End date'**
  String get embassyAuditToDate;

  /// No description provided for @embassyAuditClearFilters.
  ///
  /// In en, this message translates to:
  /// **'Clear'**
  String get embassyAuditClearFilters;

  /// No description provided for @embassyAuditInvalidDate.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid date (YYYY-MM-DD or RFC 3339).'**
  String get embassyAuditInvalidDate;

  /// No description provided for @embassyAuditLoadedCount.
  ///
  /// In en, this message translates to:
  /// **'Showing {loaded} entries'**
  String embassyAuditLoadedCount(int loaded);

  /// No description provided for @embassyAuditVerifyCta.
  ///
  /// In en, this message translates to:
  /// **'Verify integrity'**
  String get embassyAuditVerifyCta;

  /// No description provided for @embassyAuditFormatJsonl.
  ///
  /// In en, this message translates to:
  /// **'Signed JSONL'**
  String get embassyAuditFormatJsonl;

  /// No description provided for @embassyAuditFormatJson.
  ///
  /// In en, this message translates to:
  /// **'Signed JSON'**
  String get embassyAuditFormatJson;

  /// No description provided for @embassyAuditFormatCsv.
  ///
  /// In en, this message translates to:
  /// **'Signed CSV'**
  String get embassyAuditFormatCsv;

  /// No description provided for @embassyAuditExportCta.
  ///
  /// In en, this message translates to:
  /// **'Export'**
  String get embassyAuditExportCta;

  /// No description provided for @embassyAuditVerifyExportRoleNote.
  ///
  /// In en, this message translates to:
  /// **'Verify integrity and signed export are available to Owner, Operator, and Auditor roles.'**
  String get embassyAuditVerifyExportRoleNote;

  /// No description provided for @embassySessionBadge.
  ///
  /// In en, this message translates to:
  /// **'Show the unread count during this session'**
  String get embassySessionBadge;

  /// No description provided for @embassyPartialAudit.
  ///
  /// In en, this message translates to:
  /// **'Local entries are consistent. Chain verification is incomplete. Check connectivity and finalised events.'**
  String get embassyPartialAudit;

  /// No description provided for @embassyAuditVerifyOk.
  ///
  /// In en, this message translates to:
  /// **'Integrity verified: {checked} entries checked with an intact hash chain.'**
  String embassyAuditVerifyOk(int checked);

  /// No description provided for @embassyAuditVerifyBroken.
  ///
  /// In en, this message translates to:
  /// **'Tamper detected at entry #{idx} ({checked} entries checked before failure).'**
  String embassyAuditVerifyBroken(int idx, int checked);

  /// No description provided for @embassyAuditVerifyFailedGeneric.
  ///
  /// In en, this message translates to:
  /// **'Integrity check failed ({checked} entries checked).'**
  String embassyAuditVerifyFailedGeneric(int checked);

  /// No description provided for @embassyAuditChainMatch.
  ///
  /// In en, this message translates to:
  /// **'The local log matches on-chain record #{idx} ({head}).'**
  String embassyAuditChainMatch(int idx, String head);

  /// No description provided for @embassyAuditChainMismatch.
  ///
  /// In en, this message translates to:
  /// **'The local log does not match the on-chain record (on chain: {chainHead}, local #{idx}: {anchorHead}).'**
  String embassyAuditChainMismatch(
      String chainHead, int idx, String anchorHead);

  /// No description provided for @embassyAuditChainNotAnchored.
  ///
  /// In en, this message translates to:
  /// **'The audit log is not on chain yet.'**
  String get embassyAuditChainNotAnchored;

  /// No description provided for @embassyAuditBrokenBadge.
  ///
  /// In en, this message translates to:
  /// **'Tampered'**
  String get embassyAuditBrokenBadge;

  /// No description provided for @embassyAuditExportReady.
  ///
  /// In en, this message translates to:
  /// **'Exported {filename} ({count} entries, Ed25519 signed).'**
  String embassyAuditExportReady(String filename, int count);

  /// No description provided for @embassyAuditDetailTitle.
  ///
  /// In en, this message translates to:
  /// **'Audit entry #{idx}'**
  String embassyAuditDetailTitle(int idx);

  /// No description provided for @embassyAuditDetailEvent.
  ///
  /// In en, this message translates to:
  /// **'Event'**
  String get embassyAuditDetailEvent;

  /// No description provided for @embassyAuditDetailTimestamp.
  ///
  /// In en, this message translates to:
  /// **'Timestamp'**
  String get embassyAuditDetailTimestamp;

  /// No description provided for @embassyAuditDetailActor.
  ///
  /// In en, this message translates to:
  /// **'Actor'**
  String get embassyAuditDetailActor;

  /// No description provided for @embassyAuditDetailRefsSection.
  ///
  /// In en, this message translates to:
  /// **'Payload references'**
  String get embassyAuditDetailRefsSection;

  /// No description provided for @embassyAuditDetailNoRefs.
  ///
  /// In en, this message translates to:
  /// **'No payload references on this entry.'**
  String get embassyAuditDetailNoRefs;

  /// No description provided for @embassyAuditDetailChainSection.
  ///
  /// In en, this message translates to:
  /// **'Hash chain'**
  String get embassyAuditDetailChainSection;

  /// No description provided for @embassyAuditDetailPrevHash.
  ///
  /// In en, this message translates to:
  /// **'Previous hash (prev_hash)'**
  String get embassyAuditDetailPrevHash;

  /// No description provided for @embassyAuditDetailEntryHash.
  ///
  /// In en, this message translates to:
  /// **'Entry hash (entry_hash)'**
  String get embassyAuditDetailEntryHash;

  /// No description provided for @embassyAuditDetailGenesis.
  ///
  /// In en, this message translates to:
  /// **'Genesis entry (chain start)'**
  String get embassyAuditDetailGenesis;

  /// No description provided for @embassyAuditDetailBrokenWarning.
  ///
  /// In en, this message translates to:
  /// **'This entry was flagged as broken by Verify integrity.'**
  String get embassyAuditDetailBrokenWarning;

  /// No description provided for @embassyAuditAlertSse.
  ///
  /// In en, this message translates to:
  /// **'An integrity check found a problem. Run Verify integrity to see the details.'**
  String get embassyAuditAlertSse;

  /// No description provided for @embassyNodeNavLinksJobs.
  ///
  /// In en, this message translates to:
  /// **'Job approvals'**
  String get embassyNodeNavLinksJobs;

  /// No description provided for @embassyLjLede.
  ///
  /// In en, this message translates to:
  /// **'Sign inbound job approvals with an Officer wallet and set per-peer job policies. Tool links are on the Tools page.'**
  String get embassyLjLede;

  /// No description provided for @embassyLjTabLinks.
  ///
  /// In en, this message translates to:
  /// **'Tool links'**
  String get embassyLjTabLinks;

  /// No description provided for @embassyLjTabJobs.
  ///
  /// In en, this message translates to:
  /// **'Tool calls'**
  String get embassyLjTabJobs;

  /// No description provided for @embassyLjTabInbox.
  ///
  /// In en, this message translates to:
  /// **'Pending jobs'**
  String get embassyLjTabInbox;

  /// No description provided for @embassyLjOperatorOnlyWrite.
  ///
  /// In en, this message translates to:
  /// **'Only an Operator can propose, negotiate, grant, or revoke tool links and send tool calls.'**
  String get embassyLjOperatorOnlyWrite;

  /// No description provided for @embassyLjOfficerOnlyDecide.
  ///
  /// In en, this message translates to:
  /// **'Only an Officer can approve inbound jobs, with a wallet signature.'**
  String get embassyLjOfficerOnlyDecide;

  /// No description provided for @embassyLjSignJob.
  ///
  /// In en, this message translates to:
  /// **'On-chain job id'**
  String get embassyLjSignJob;

  /// No description provided for @embassyLjSignTool.
  ///
  /// In en, this message translates to:
  /// **'Tool'**
  String get embassyLjSignTool;

  /// No description provided for @embassyLjSignPeer.
  ///
  /// In en, this message translates to:
  /// **'Caller node'**
  String get embassyLjSignPeer;

  /// No description provided for @embassyLjSignReasonCode.
  ///
  /// In en, this message translates to:
  /// **'Reason code'**
  String get embassyLjSignReasonCode;

  /// No description provided for @embassyLjSignNote.
  ///
  /// In en, this message translates to:
  /// **'Officer note'**
  String get embassyLjSignNote;

  /// No description provided for @embassyLjApproveAction.
  ///
  /// In en, this message translates to:
  /// **'Approve inbound job'**
  String get embassyLjApproveAction;

  /// No description provided for @embassyLjRejectAction.
  ///
  /// In en, this message translates to:
  /// **'Reject inbound job'**
  String get embassyLjRejectAction;

  /// No description provided for @embassyLjDecisionApplied.
  ///
  /// In en, this message translates to:
  /// **'Signed job decision recorded ({status}).'**
  String embassyLjDecisionApplied(String status);

  /// No description provided for @embassyLjNoJobs.
  ///
  /// In en, this message translates to:
  /// **'No tool calls recorded on this node yet.'**
  String get embassyLjNoJobs;

  /// No description provided for @embassyLjDirectionOut.
  ///
  /// In en, this message translates to:
  /// **'Outbound'**
  String get embassyLjDirectionOut;

  /// No description provided for @embassyLjDirectionIn.
  ///
  /// In en, this message translates to:
  /// **'Inbound'**
  String get embassyLjDirectionIn;

  /// No description provided for @embassyNodeNavSettings.
  ///
  /// In en, this message translates to:
  /// **'Settings'**
  String get embassyNodeNavSettings;

  /// No description provided for @embassySettingsIdentity.
  ///
  /// In en, this message translates to:
  /// **'Node identity'**
  String get embassySettingsIdentity;

  /// No description provided for @embassySettingsCritical.
  ///
  /// In en, this message translates to:
  /// **'Key and registration actions'**
  String get embassySettingsCritical;

  /// No description provided for @embassySettingsCurrent.
  ///
  /// In en, this message translates to:
  /// **'In use now'**
  String get embassySettingsCurrent;

  /// No description provided for @embassySettingsChange.
  ///
  /// In en, this message translates to:
  /// **'Change'**
  String get embassySettingsChange;

  /// No description provided for @embassySettingsKeyRow.
  ///
  /// In en, this message translates to:
  /// **'Encryption key'**
  String get embassySettingsKeyRow;

  /// No description provided for @embassySettingsKeyRowDesc.
  ///
  /// In en, this message translates to:
  /// **'A new key is published on chain.'**
  String get embassySettingsKeyRowDesc;

  /// No description provided for @embassySettingsRegistryRow.
  ///
  /// In en, this message translates to:
  /// **'Registry entry'**
  String get embassySettingsRegistryRow;

  /// No description provided for @embassySettingsRegistryRowDesc.
  ///
  /// In en, this message translates to:
  /// **'Other nodes can no longer find this node or send it jobs.'**
  String get embassySettingsRegistryRowDesc;

  /// No description provided for @embassySettingsNodeAddress.
  ///
  /// In en, this message translates to:
  /// **'Node address'**
  String get embassySettingsNodeAddress;

  /// No description provided for @embassySettingsAddRange.
  ///
  /// In en, this message translates to:
  /// **'Add network'**
  String get embassySettingsAddRange;

  /// No description provided for @embassySettingsRemoveRange.
  ///
  /// In en, this message translates to:
  /// **'Remove network'**
  String get embassySettingsRemoveRange;

  /// No description provided for @embassySettingsHealthOnly.
  ///
  /// In en, this message translates to:
  /// **'This node only reports the running model’s health. The new settings were not tested.'**
  String get embassySettingsHealthOnly;

  /// No description provided for @embassySettingsWaiting.
  ///
  /// In en, this message translates to:
  /// **'Restart pending'**
  String get embassySettingsWaiting;

  /// No description provided for @embassySettingsTitle.
  ///
  /// In en, this message translates to:
  /// **'Node settings'**
  String get embassySettingsTitle;

  /// No description provided for @embassySettingsLede.
  ///
  /// In en, this message translates to:
  /// **'Configure the local language model, default tool data classification, allow-listed CIDRs, notification channels, and review on-chain Officer roles.'**
  String get embassySettingsLede;

  /// No description provided for @embassySettingsLoadError.
  ///
  /// In en, this message translates to:
  /// **'Could not load node settings.'**
  String get embassySettingsLoadError;

  /// No description provided for @embassySettingsRetry.
  ///
  /// In en, this message translates to:
  /// **'Retry'**
  String get embassySettingsRetry;

  /// No description provided for @embassySettingsReadOnlyOwner.
  ///
  /// In en, this message translates to:
  /// **'Viewing as Owner (read-only). Only an Operator can edit these settings.'**
  String get embassySettingsReadOnlyOwner;

  /// No description provided for @embassySettingsRestartNotice.
  ///
  /// In en, this message translates to:
  /// **'Saved changes will apply when the node restarts.'**
  String get embassySettingsRestartNotice;

  /// No description provided for @embassySettingsSavedBanner.
  ///
  /// In en, this message translates to:
  /// **'Settings saved.'**
  String get embassySettingsSavedBanner;

  /// No description provided for @embassySettingsSectionLlm.
  ///
  /// In en, this message translates to:
  /// **'Language model'**
  String get embassySettingsSectionLlm;

  /// No description provided for @embassySettingsCredentialLockedNote.
  ///
  /// In en, this message translates to:
  /// **'Provider and endpoint URL are locked by your deployment. You can change the model ID.'**
  String get embassySettingsCredentialLockedNote;

  /// No description provided for @embassySettingsProviderLabel.
  ///
  /// In en, this message translates to:
  /// **'Provider'**
  String get embassySettingsProviderLabel;

  /// No description provided for @embassySettingsProviderDesc.
  ///
  /// In en, this message translates to:
  /// **'Local Ollama or Foundry Local is recommended for on-prem execution.'**
  String get embassySettingsProviderDesc;

  /// No description provided for @embassySettingsProviderOllama.
  ///
  /// In en, this message translates to:
  /// **'Ollama (local)'**
  String get embassySettingsProviderOllama;

  /// No description provided for @embassySettingsProviderFoundry.
  ///
  /// In en, this message translates to:
  /// **'Foundry Local (local)'**
  String get embassySettingsProviderFoundry;

  /// No description provided for @embassySettingsProviderOpenAiCompat.
  ///
  /// In en, this message translates to:
  /// **'OpenAI-compatible'**
  String get embassySettingsProviderOpenAiCompat;

  /// No description provided for @embassySettingsProviderOpenAi.
  ///
  /// In en, this message translates to:
  /// **'OpenAI (cloud)'**
  String get embassySettingsProviderOpenAi;

  /// No description provided for @embassySettingsProviderAnthropic.
  ///
  /// In en, this message translates to:
  /// **'Anthropic Claude (cloud)'**
  String get embassySettingsProviderAnthropic;

  /// No description provided for @embassySettingsProviderStub.
  ///
  /// In en, this message translates to:
  /// **'Stub (deterministic test mode)'**
  String get embassySettingsProviderStub;

  /// No description provided for @embassySettingsBaseUrlLabel.
  ///
  /// In en, this message translates to:
  /// **'Server URL'**
  String get embassySettingsBaseUrlLabel;

  /// No description provided for @embassySettingsBaseUrlHelper.
  ///
  /// In en, this message translates to:
  /// **'HTTP(S) URL without credentials, query parameters, or fragments.'**
  String get embassySettingsBaseUrlHelper;

  /// No description provided for @embassySettingsBaseUrlInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid http:// or https:// URL without credentials, query, or fragment.'**
  String get embassySettingsBaseUrlInvalid;

  /// No description provided for @embassySettingsBaseUrlRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter the server URL.'**
  String get embassySettingsBaseUrlRequired;

  /// No description provided for @embassySettingsModelLabel.
  ///
  /// In en, this message translates to:
  /// **'Model ID'**
  String get embassySettingsModelLabel;

  /// No description provided for @embassySettingsModelHelper.
  ///
  /// In en, this message translates to:
  /// **'Example: phi-3.5-mini, llama3.1:8b, or sonnet.'**
  String get embassySettingsModelHelper;

  /// No description provided for @embassySettingsModelInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter a model ID (1–200 characters).'**
  String get embassySettingsModelInvalid;

  /// No description provided for @embassySettingsCloudFlagLabel.
  ///
  /// In en, this message translates to:
  /// **'Allow cloud LLM'**
  String get embassySettingsCloudFlagLabel;

  /// No description provided for @embassySettingsCloudFlagDesc.
  ///
  /// In en, this message translates to:
  /// **'Cloud access also requires permission in the agreement.'**
  String get embassySettingsCloudFlagDesc;

  /// No description provided for @embassySettingsCloudActiveWarning.
  ///
  /// In en, this message translates to:
  /// **'Cloud LLM opt-in is enabled. Prompts and tool outputs may leave the node.'**
  String get embassySettingsCloudActiveWarning;

  /// No description provided for @embassySettingsCloudRequiredWarning.
  ///
  /// In en, this message translates to:
  /// **'Allow cloud access or choose a local server.'**
  String get embassySettingsCloudRequiredWarning;

  /// No description provided for @embassySettingsCloudDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Enable cloud LLM opt-in?'**
  String get embassySettingsCloudDialogTitle;

  /// No description provided for @embassySettingsCloudDialogWarning.
  ///
  /// In en, this message translates to:
  /// **'Embassy\'s core privacy rule is that raw data never leaves the provider node. Enabling cloud LLM allows execution prompts to be sent to an external model host when an agreement permits it.'**
  String get embassySettingsCloudDialogWarning;

  /// No description provided for @embassySettingsCloudStep1Title.
  ///
  /// In en, this message translates to:
  /// **'Step 1 — Acknowledge external data transfer'**
  String get embassySettingsCloudStep1Title;

  /// No description provided for @embassySettingsCloudStep1Desc.
  ///
  /// In en, this message translates to:
  /// **'I understand that enabling cloud LLM permits prompt data to leave this node.'**
  String get embassySettingsCloudStep1Desc;

  /// No description provided for @embassySettingsCloudStep2Label.
  ///
  /// In en, this message translates to:
  /// **'Step 2 — Type {keyword} to confirm'**
  String embassySettingsCloudStep2Label(String keyword);

  /// No description provided for @embassySettingsCloudConfirmButton.
  ///
  /// In en, this message translates to:
  /// **'Enable cloud LLM'**
  String get embassySettingsCloudConfirmButton;

  /// No description provided for @embassySettingsTestLlm.
  ///
  /// In en, this message translates to:
  /// **'Test connection'**
  String get embassySettingsTestLlm;

  /// No description provided for @embassySettingsLlmTestOk.
  ///
  /// In en, this message translates to:
  /// **'Connection succeeded in {ms} ms ({count} models reported).'**
  String embassySettingsLlmTestOk(int ms, int count);

  /// No description provided for @embassySettingsLlmTestModelMissing.
  ///
  /// In en, this message translates to:
  /// **'Endpoint reachable in {ms} ms ({count} models), but \"{model}\" was not listed.'**
  String embassySettingsLlmTestModelMissing(String model, int count, int ms);

  /// No description provided for @embassySettingsLlmTestAuthFailed.
  ///
  /// In en, this message translates to:
  /// **'Endpoint reachable, but authentication failed (HTTP {status}).'**
  String embassySettingsLlmTestAuthFailed(int status);

  /// No description provided for @embassySettingsLlmTestFailed.
  ///
  /// In en, this message translates to:
  /// **'LLM probe reported status: {status}.'**
  String embassySettingsLlmTestFailed(String status);

  /// No description provided for @embassySettingsSectionDataClass.
  ///
  /// In en, this message translates to:
  /// **'Data and network'**
  String get embassySettingsSectionDataClass;

  /// No description provided for @embassySettingsDataClassDesc.
  ///
  /// In en, this message translates to:
  /// **'The default applies to newly imported tools.'**
  String get embassySettingsDataClassDesc;

  /// No description provided for @embassySettingsDefaultClassLabel.
  ///
  /// In en, this message translates to:
  /// **'Default data class'**
  String get embassySettingsDefaultClassLabel;

  /// No description provided for @embassySettingsDefaultClassHint.
  ///
  /// In en, this message translates to:
  /// **'Confidential tools are never exposed to agents.'**
  String get embassySettingsDefaultClassHint;

  /// No description provided for @embassySettingsDataClassAuto.
  ///
  /// In en, this message translates to:
  /// **'Automatic (spec heuristics)'**
  String get embassySettingsDataClassAuto;

  /// No description provided for @embassySettingsCidrsLabel.
  ///
  /// In en, this message translates to:
  /// **'Allowed networks (CIDR)'**
  String get embassySettingsCidrsLabel;

  /// No description provided for @embassySettingsCidrsHelper.
  ///
  /// In en, this message translates to:
  /// **'Add one IP prefix per row, for example 10.0.0.0/8.'**
  String get embassySettingsCidrsHelper;

  /// No description provided for @embassySettingsCidrsInvalid.
  ///
  /// In en, this message translates to:
  /// **'Invalid CIDR prefix: {cidr}'**
  String embassySettingsCidrsInvalid(String cidr);

  /// No description provided for @embassySettingsEmailEnabled.
  ///
  /// In en, this message translates to:
  /// **'Enabled'**
  String get embassySettingsEmailEnabled;

  /// No description provided for @embassySettingsEmailDisabled.
  ///
  /// In en, this message translates to:
  /// **'Disabled'**
  String get embassySettingsEmailDisabled;

  /// No description provided for @embassySettingsSectionOfficers.
  ///
  /// In en, this message translates to:
  /// **'Permissions'**
  String get embassySettingsSectionOfficers;

  /// No description provided for @embassySettingsOfficersDesc.
  ///
  /// In en, this message translates to:
  /// **'Only active Officers can sign agreements and approve reports.'**
  String get embassySettingsOfficersDesc;

  /// No description provided for @embassySettingsOfficerActive.
  ///
  /// In en, this message translates to:
  /// **'Active'**
  String get embassySettingsOfficerActive;

  /// No description provided for @embassySettingsOfficerRevoked.
  ///
  /// In en, this message translates to:
  /// **'Revoked'**
  String get embassySettingsOfficerRevoked;

  /// No description provided for @embassySettingsOfficerBlock.
  ///
  /// In en, this message translates to:
  /// **'Finalized at block #{block}'**
  String embassySettingsOfficerBlock(int block);

  /// No description provided for @embassySettingsOfficersUnavailable.
  ///
  /// In en, this message translates to:
  /// **'This node cannot read the Officer list from the chain.'**
  String get embassySettingsOfficersUnavailable;

  /// No description provided for @embassySettingsOfficersEmpty.
  ///
  /// In en, this message translates to:
  /// **'No Officers recorded on chain yet.'**
  String get embassySettingsOfficersEmpty;

  /// No description provided for @embassySettingsBackToSettings.
  ///
  /// In en, this message translates to:
  /// **'Back to Settings'**
  String get embassySettingsBackToSettings;

  /// No description provided for @embassySettingsUnsavedHint.
  ///
  /// In en, this message translates to:
  /// **'You have unsaved changes.'**
  String get embassySettingsUnsavedHint;

  /// No description provided for @embassySettingsReset.
  ///
  /// In en, this message translates to:
  /// **'Discard changes'**
  String get embassySettingsReset;

  /// No description provided for @embassySettingsSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get embassySettingsSave;

  /// No description provided for @embassyNodeLiveReconnecting.
  ///
  /// In en, this message translates to:
  /// **'Reconnecting…'**
  String get embassyNodeLiveReconnecting;

  /// No description provided for @embassyNodeLiveConnecting.
  ///
  /// In en, this message translates to:
  /// **'Connecting…'**
  String get embassyNodeLiveConnecting;

  /// No description provided for @embassyNodeReconnectBanner.
  ///
  /// In en, this message translates to:
  /// **'Live updates disconnected — reconnecting…'**
  String get embassyNodeReconnectBanner;

  /// No description provided for @embassyNodeReconnectBannerWithCursor.
  ///
  /// In en, this message translates to:
  /// **'Live updates disconnected — reconnecting from event #{id}…'**
  String embassyNodeReconnectBannerWithCursor(String id);

  /// No description provided for @embassyNodeReconnectNow.
  ///
  /// In en, this message translates to:
  /// **'Reconnect now'**
  String get embassyNodeReconnectNow;

  /// No description provided for @embassyRunLiveTitle.
  ///
  /// In en, this message translates to:
  /// **'Live progress'**
  String get embassyRunLiveTitle;

  /// No description provided for @embassyRunLiveStreaming.
  ///
  /// In en, this message translates to:
  /// **'Streaming live'**
  String get embassyRunLiveStreaming;

  /// No description provided for @embassyRunLiveEventStarted.
  ///
  /// In en, this message translates to:
  /// **'Run started'**
  String get embassyRunLiveEventStarted;

  /// No description provided for @embassyRunLiveEventTurn.
  ///
  /// In en, this message translates to:
  /// **'Agent turn'**
  String get embassyRunLiveEventTurn;

  /// No description provided for @embassyRunLiveEventValidated.
  ///
  /// In en, this message translates to:
  /// **'Report validated'**
  String get embassyRunLiveEventValidated;

  /// No description provided for @embassyRunLiveEventFinished.
  ///
  /// In en, this message translates to:
  /// **'Run finished'**
  String get embassyRunLiveEventFinished;

  /// No description provided for @embassyRunLiveEventFailed.
  ///
  /// In en, this message translates to:
  /// **'Run failed'**
  String get embassyRunLiveEventFailed;

  /// No description provided for @embassyRunLiveEventPending.
  ///
  /// In en, this message translates to:
  /// **'Queued for Officer approval'**
  String get embassyRunLiveEventPending;

  /// No description provided for @embassyRunLiveEventDecided.
  ///
  /// In en, this message translates to:
  /// **'Officer decision recorded'**
  String get embassyRunLiveEventDecided;

  /// No description provided for @embassyRunLiveEventAnchored.
  ///
  /// In en, this message translates to:
  /// **'Written to chain'**
  String get embassyRunLiveEventAnchored;

  /// No description provided for @embassyRunLiveEventDelivery.
  ///
  /// In en, this message translates to:
  /// **'Delivery update'**
  String get embassyRunLiveEventDelivery;

  /// No description provided for @embassyRunLiveTurnNum.
  ///
  /// In en, this message translates to:
  /// **'Turn {turn}'**
  String embassyRunLiveTurnNum(String turn);

  /// No description provided for @embassySignSummaryWho.
  ///
  /// In en, this message translates to:
  /// **'Signer (Who)'**
  String get embassySignSummaryWho;

  /// No description provided for @embassySignSummaryWhat.
  ///
  /// In en, this message translates to:
  /// **'Action (What)'**
  String get embassySignSummaryWhat;

  /// No description provided for @embassySignSummaryNode.
  ///
  /// In en, this message translates to:
  /// **'Target node'**
  String get embassySignSummaryNode;

  /// No description provided for @embassySignActionRegisterNode.
  ///
  /// In en, this message translates to:
  /// **'Register node on EmbassyRegistry v2'**
  String get embassySignActionRegisterNode;

  /// No description provided for @embassySignActionAddOfficer.
  ///
  /// In en, this message translates to:
  /// **'Grant Officer role to {wallet}'**
  String embassySignActionAddOfficer(String wallet);

  /// No description provided for @embassySignActionRemoveOfficer.
  ///
  /// In en, this message translates to:
  /// **'Revoke Officer role from {wallet}'**
  String embassySignActionRemoveOfficer(String wallet);

  /// No description provided for @embassySignActionFreezeNode.
  ///
  /// In en, this message translates to:
  /// **'Emergency freeze node (stops all operations)'**
  String get embassySignActionFreezeNode;

  /// No description provided for @embassySignNoGasNote.
  ///
  /// In en, this message translates to:
  /// **'Owner and Officer wallets pay zero gas — only the node Operator submits transactions.'**
  String get embassySignNoGasNote;

  /// No description provided for @embassyNetworkMonadSwitchHint.
  ///
  /// In en, this message translates to:
  /// **'EIP-712 signatures require your wallet to be on Monad Testnet (10143). No MON funds are required.'**
  String get embassyNetworkMonadSwitchHint;

  /// No description provided for @embassyOfficersStatusUnregistered.
  ///
  /// In en, this message translates to:
  /// **'This node is not registered on chain.'**
  String get embassyOfficersStatusUnregistered;

  /// No description provided for @embassyOfficersOwnerBackupNote.
  ///
  /// In en, this message translates to:
  /// **'Keep the seed phrase backed up offline. If this wallet is lost, Officers cannot be changed and the node cannot be frozen.'**
  String get embassyOfficersOwnerBackupNote;

  /// No description provided for @embassyOfficersBadgeAwaitingOwner.
  ///
  /// In en, this message translates to:
  /// **'Awaiting Owner signature'**
  String get embassyOfficersBadgeAwaitingOwner;

  /// No description provided for @embassyOfficersBadgePendingChain.
  ///
  /// In en, this message translates to:
  /// **'Pending on chain'**
  String get embassyOfficersBadgePendingChain;

  /// No description provided for @embassyOfficersActionGrant.
  ///
  /// In en, this message translates to:
  /// **'Add Officer'**
  String get embassyOfficersActionGrant;

  /// No description provided for @embassyOfficersActionRevoke.
  ///
  /// In en, this message translates to:
  /// **'Remove Officer'**
  String get embassyOfficersActionRevoke;

  /// No description provided for @embassyOfficersProposedBy.
  ///
  /// In en, this message translates to:
  /// **'Proposed by {wallet}'**
  String embassyOfficersProposedBy(String wallet);

  /// No description provided for @embassyOfficersTxHash.
  ///
  /// In en, this message translates to:
  /// **'Tx: {hash}'**
  String embassyOfficersTxHash(String hash);

  /// No description provided for @embassyOfficersSignProposalCta.
  ///
  /// In en, this message translates to:
  /// **'Review & sign'**
  String get embassyOfficersSignProposalCta;

  /// No description provided for @embassyOfficersCancelProposalCta.
  ///
  /// In en, this message translates to:
  /// **'Cancel proposal'**
  String get embassyOfficersCancelProposalCta;

  /// No description provided for @embassyOfficersWaitingOwnerHint.
  ///
  /// In en, this message translates to:
  /// **'Waiting for the bound Owner wallet ({owner}) to review and sign this proposal.'**
  String embassyOfficersWaitingOwnerHint(String owner);

  /// No description provided for @embassyOfficersAddDescOperator.
  ///
  /// In en, this message translates to:
  /// **'As the Operator you propose a wallet. It waits until the Owner signs.'**
  String get embassyOfficersAddDescOperator;

  /// No description provided for @embassyOfficersAddDescOwner.
  ///
  /// In en, this message translates to:
  /// **'Enter the wallet address of the new Officer. You sign with the Owner wallet in the next step.'**
  String get embassyOfficersAddDescOwner;

  /// No description provided for @embassyOfficersWalletLabel.
  ///
  /// In en, this message translates to:
  /// **'Officer wallet address'**
  String get embassyOfficersWalletLabel;

  /// No description provided for @embassyOfficersWalletHint.
  ///
  /// In en, this message translates to:
  /// **'0x… (40 hex characters, must differ from the node Operator)'**
  String get embassyOfficersWalletHint;

  /// No description provided for @embassyOfficersErrEmpty.
  ///
  /// In en, this message translates to:
  /// **'Enter an Officer wallet address.'**
  String get embassyOfficersErrEmpty;

  /// No description provided for @embassyOfficersErrInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid 0x wallet address (40 hex characters, non-zero).'**
  String get embassyOfficersErrInvalid;

  /// No description provided for @embassyOfficersErrMatchesOperator.
  ///
  /// In en, this message translates to:
  /// **'The node’s Operator wallet cannot be an Officer.'**
  String get embassyOfficersErrMatchesOperator;

  /// No description provided for @embassyOfficersErrAlreadyActive.
  ///
  /// In en, this message translates to:
  /// **'This wallet is already an active Officer.'**
  String get embassyOfficersErrAlreadyActive;

  /// No description provided for @embassyOfficersErrAlreadyPending.
  ///
  /// In en, this message translates to:
  /// **'A pending change already exists for this wallet.'**
  String get embassyOfficersErrAlreadyPending;

  /// No description provided for @embassyOfficersProposeAddCta.
  ///
  /// In en, this message translates to:
  /// **'Propose Officer'**
  String get embassyOfficersProposeAddCta;

  /// No description provided for @embassyOfficersSendProposalCta.
  ///
  /// In en, this message translates to:
  /// **'Send proposal'**
  String get embassyOfficersSendProposalCta;

  /// No description provided for @embassyOfficersGrantAddCta.
  ///
  /// In en, this message translates to:
  /// **'Review & sign'**
  String get embassyOfficersGrantAddCta;

  /// No description provided for @embassyOfficersProposedSnack.
  ///
  /// In en, this message translates to:
  /// **'Officer change proposed — waiting for Owner signature.'**
  String get embassyOfficersProposedSnack;

  /// No description provided for @embassyOfficersSubmittedSnack.
  ///
  /// In en, this message translates to:
  /// **'Change sent to the chain, waiting for it to become final.'**
  String get embassyOfficersSubmittedSnack;

  /// No description provided for @embassyOfficersCancelledSnack.
  ///
  /// In en, this message translates to:
  /// **'Pending Officer proposal cancelled.'**
  String get embassyOfficersCancelledSnack;

  /// No description provided for @embassyOfficersRemoveProposeCta.
  ///
  /// In en, this message translates to:
  /// **'Propose removal'**
  String get embassyOfficersRemoveProposeCta;

  /// No description provided for @embassyOfficersRemoveSignCta.
  ///
  /// In en, this message translates to:
  /// **'Remove Officer'**
  String get embassyOfficersRemoveSignCta;

  /// No description provided for @embassyOfficersFreezeSection.
  ///
  /// In en, this message translates to:
  /// **'Emergency'**
  String get embassyOfficersFreezeSection;

  /// No description provided for @embassyOfficersFreezeDesc.
  ///
  /// In en, this message translates to:
  /// **'Disables the node permanently. The same Operator address cannot register again.'**
  String get embassyOfficersFreezeDesc;

  /// No description provided for @embassyOfficersFreezeActiveBanner.
  ///
  /// In en, this message translates to:
  /// **'This node is permanently frozen. Generate a new operator key, register a new node with the Owner signature, then restore peer links and Officer permissions.'**
  String get embassyOfficersFreezeActiveBanner;

  /// No description provided for @embassyOfficersFreezeOperatorNote.
  ///
  /// In en, this message translates to:
  /// **'Only the Owner can freeze the node. Sign in with the Owner wallet to do it.'**
  String get embassyOfficersFreezeOperatorNote;

  /// No description provided for @embassyOfficersFreezeCta.
  ///
  /// In en, this message translates to:
  /// **'Freeze node'**
  String get embassyOfficersFreezeCta;

  /// No description provided for @embassyOfficersFreezeDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Emergency freeze this node?'**
  String get embassyOfficersFreezeDialogTitle;

  /// No description provided for @embassyOfficersFreezeDialogWarn.
  ///
  /// In en, this message translates to:
  /// **'This action is permanent. Nobody, including the Owner, can reactivate this address. Recovery requires a new operator key and a new node registration.'**
  String get embassyOfficersFreezeDialogWarn;

  /// No description provided for @embassyOfficersFreezeStep1Title.
  ///
  /// In en, this message translates to:
  /// **'Step 1 — Acknowledge immediate halt'**
  String get embassyOfficersFreezeStep1Title;

  /// No description provided for @embassyOfficersFreezeStep1Desc.
  ///
  /// In en, this message translates to:
  /// **'I understand this node will immediately stop agreements, writing reports to the chain, and peer deliveries.'**
  String get embassyOfficersFreezeStep1Desc;

  /// No description provided for @embassyOfficersFreezeStep2Label.
  ///
  /// In en, this message translates to:
  /// **'Step 2 — Type {keyword} to proceed to EIP-712 signature'**
  String embassyOfficersFreezeStep2Label(String keyword);

  /// No description provided for @embassyOfficersFreezeConfirmBtn.
  ///
  /// In en, this message translates to:
  /// **'Continue to Owner signature'**
  String get embassyOfficersFreezeConfirmBtn;

  /// No description provided for @embassyOfficersFreezeSubmittedSnack.
  ///
  /// In en, this message translates to:
  /// **'FreezeNode submitted on chain — waiting for finalized NodeFrozen.'**
  String get embassyOfficersFreezeSubmittedSnack;

  /// No description provided for @embassyOfficersFreezePendingNote.
  ///
  /// In en, this message translates to:
  /// **'Emergency freeze submitted on chain (tx {hash}) — waiting for finalized NodeFrozen.'**
  String embassyOfficersFreezePendingNote(String hash);

  /// No description provided for @loreSearchPlaceholder.
  ///
  /// In en, this message translates to:
  /// **'Search every Lore channel'**
  String get loreSearchPlaceholder;

  /// No description provided for @loreSearchChannelLabel.
  ///
  /// In en, this message translates to:
  /// **'Channel'**
  String get loreSearchChannelLabel;

  /// No description provided for @loreSearchChannelAll.
  ///
  /// In en, this message translates to:
  /// **'All channels'**
  String get loreSearchChannelAll;

  /// No description provided for @loreChannelDocuments.
  ///
  /// In en, this message translates to:
  /// **'Documents'**
  String get loreChannelDocuments;

  /// No description provided for @loreChannelMemory.
  ///
  /// In en, this message translates to:
  /// **'Memory'**
  String get loreChannelMemory;

  /// No description provided for @loreChannelWiki.
  ///
  /// In en, this message translates to:
  /// **'Wiki'**
  String get loreChannelWiki;

  /// No description provided for @loreChannelSkills.
  ///
  /// In en, this message translates to:
  /// **'Skills'**
  String get loreChannelSkills;

  /// No description provided for @loreChannelCode.
  ///
  /// In en, this message translates to:
  /// **'Code'**
  String get loreChannelCode;

  /// No description provided for @loreSearchResultsKicker.
  ///
  /// In en, this message translates to:
  /// **'ALL CHANNELS'**
  String get loreSearchResultsKicker;

  /// No description provided for @loreSearchResultCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 result} other{{count} results}}'**
  String loreSearchResultCount(int count);

  /// No description provided for @loreSearchBasesSearched.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =0{No knowledge base searched} =1{Searched 1 knowledge base} other{Searched {count} knowledge bases}}'**
  String loreSearchBasesSearched(int count);

  /// No description provided for @loreSearchPartial.
  ///
  /// In en, this message translates to:
  /// **'Results may be incomplete. These channels did not answer in time: {channels}.'**
  String loreSearchPartial(String channels);

  /// No description provided for @loreSearchEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'Nothing matched'**
  String get loreSearchEmptyTitle;

  /// No description provided for @loreSearchEmptyHint.
  ///
  /// In en, this message translates to:
  /// **'Try other words, or widen the channel filter.'**
  String get loreSearchEmptyHint;

  /// No description provided for @loreSearchErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'Search failed'**
  String get loreSearchErrorTitle;

  /// No description provided for @loreSearchErrorHint.
  ///
  /// In en, this message translates to:
  /// **'Check your connection and try again.'**
  String get loreSearchErrorHint;

  /// No description provided for @loreSearchClear.
  ///
  /// In en, this message translates to:
  /// **'Clear search'**
  String get loreSearchClear;

  /// No description provided for @loreSearchOpenOriginal.
  ///
  /// In en, this message translates to:
  /// **'Open original'**
  String get loreSearchOpenOriginal;

  /// No description provided for @loreSearchMorePassages.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{+1 more passage in this document} other{+{count} more passages in this document}}'**
  String loreSearchMorePassages(int count);

  /// No description provided for @loreEnvTest.
  ///
  /// In en, this message translates to:
  /// **'Test'**
  String get loreEnvTest;

  /// No description provided for @loreEnvStaging.
  ///
  /// In en, this message translates to:
  /// **'Staging'**
  String get loreEnvStaging;

  /// No description provided for @loreEnvProduction.
  ///
  /// In en, this message translates to:
  /// **'Production'**
  String get loreEnvProduction;

  /// No description provided for @loreCompareKicker.
  ///
  /// In en, this message translates to:
  /// **'LORE · COMPARE'**
  String get loreCompareKicker;

  /// No description provided for @loreCompareTitle.
  ///
  /// In en, this message translates to:
  /// **'Comparison'**
  String get loreCompareTitle;

  /// No description provided for @loreCompareSourcesHeading.
  ///
  /// In en, this message translates to:
  /// **'Sources'**
  String get loreCompareSourcesHeading;

  /// No description provided for @loreCompareStatementsHeading.
  ///
  /// In en, this message translates to:
  /// **'Statements'**
  String get loreCompareStatementsHeading;

  /// No description provided for @loreCompareSummary.
  ///
  /// In en, this message translates to:
  /// **'{agree} agree · {conflict} conflict · {missing} missing'**
  String loreCompareSummary(int agree, int conflict, int missing);

  /// No description provided for @loreCompareOrigins.
  ///
  /// In en, this message translates to:
  /// **'{count} independent sources'**
  String loreCompareOrigins(int count);

  /// No description provided for @loreVerdictAgree.
  ///
  /// In en, this message translates to:
  /// **'Agree'**
  String get loreVerdictAgree;

  /// No description provided for @loreVerdictConflict.
  ///
  /// In en, this message translates to:
  /// **'Conflict'**
  String get loreVerdictConflict;

  /// No description provided for @loreVerdictScope.
  ///
  /// In en, this message translates to:
  /// **'Different scope'**
  String get loreVerdictScope;

  /// No description provided for @loreVerdictSingle.
  ///
  /// In en, this message translates to:
  /// **'One source'**
  String get loreVerdictSingle;

  /// No description provided for @loreCompareMissing.
  ///
  /// In en, this message translates to:
  /// **'Not stated in every source'**
  String get loreCompareMissing;

  /// No description provided for @loreCompareUnverifiedProd.
  ///
  /// In en, this message translates to:
  /// **'Not verified in production'**
  String get loreCompareUnverifiedProd;

  /// No description provided for @loreCompareDiffers.
  ///
  /// In en, this message translates to:
  /// **'Differs by'**
  String get loreCompareDiffers;

  /// No description provided for @loreCompareDiffEnvironment.
  ///
  /// In en, this message translates to:
  /// **'environment'**
  String get loreCompareDiffEnvironment;

  /// No description provided for @loreCompareDiffPeriod.
  ///
  /// In en, this message translates to:
  /// **'period'**
  String get loreCompareDiffPeriod;

  /// No description provided for @loreCompareDiffBusiness.
  ///
  /// In en, this message translates to:
  /// **'business'**
  String get loreCompareDiffBusiness;

  /// No description provided for @loreCompareNotStated.
  ///
  /// In en, this message translates to:
  /// **'not stated'**
  String get loreCompareNotStated;

  /// No description provided for @loreCompareEmpty.
  ///
  /// In en, this message translates to:
  /// **'No comparable statements'**
  String get loreCompareEmpty;

  /// No description provided for @loreCompareEmptyHint.
  ///
  /// In en, this message translates to:
  /// **'Lore compares lines written as \"name: value\" and two-column tables.'**
  String get loreCompareEmptyHint;

  /// No description provided for @loreCompareError.
  ///
  /// In en, this message translates to:
  /// **'The comparison could not be made'**
  String get loreCompareError;

  /// No description provided for @loreCompareErrorHint.
  ///
  /// In en, this message translates to:
  /// **'A source may have changed or you may no longer have access to it.'**
  String get loreCompareErrorHint;

  /// No description provided for @loreDraftWiki.
  ///
  /// In en, this message translates to:
  /// **'Propose a Wiki change'**
  String get loreDraftWiki;

  /// No description provided for @loreDraftSkill.
  ///
  /// In en, this message translates to:
  /// **'Draft a Skill'**
  String get loreDraftSkill;

  /// No description provided for @loreDraftTitleLabel.
  ///
  /// In en, this message translates to:
  /// **'Title'**
  String get loreDraftTitleLabel;

  /// No description provided for @loreDraftTargetLabel.
  ///
  /// In en, this message translates to:
  /// **'Knowledge base'**
  String get loreDraftTargetLabel;

  /// No description provided for @loreDraftCreate.
  ///
  /// In en, this message translates to:
  /// **'Create draft'**
  String get loreDraftCreate;

  /// No description provided for @loreDraftCreated.
  ///
  /// In en, this message translates to:
  /// **'Draft sent for review'**
  String get loreDraftCreated;

  /// No description provided for @loreDraftExcluded.
  ///
  /// In en, this message translates to:
  /// **'{count} statements were left out (secret, personal data or code)'**
  String loreDraftExcluded(int count);

  /// No description provided for @loreDraftFailed.
  ///
  /// In en, this message translates to:
  /// **'The draft could not be created'**
  String get loreDraftFailed;

  /// No description provided for @loreVersionsAction.
  ///
  /// In en, this message translates to:
  /// **'History'**
  String get loreVersionsAction;

  /// No description provided for @loreVersionsTitle.
  ///
  /// In en, this message translates to:
  /// **'Version history'**
  String get loreVersionsTitle;

  /// No description provided for @loreVersionsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No history yet'**
  String get loreVersionsEmpty;

  /// No description provided for @loreVersionLabel.
  ///
  /// In en, this message translates to:
  /// **'Version {version}'**
  String loreVersionLabel(int version);

  /// No description provided for @loreChangeCreated.
  ///
  /// In en, this message translates to:
  /// **'Created'**
  String get loreChangeCreated;

  /// No description provided for @loreChangeEdited.
  ///
  /// In en, this message translates to:
  /// **'Edited'**
  String get loreChangeEdited;

  /// No description provided for @loreChangeSynthesized.
  ///
  /// In en, this message translates to:
  /// **'Written from documents'**
  String get loreChangeSynthesized;

  /// No description provided for @loreChangeApproved.
  ///
  /// In en, this message translates to:
  /// **'Approved'**
  String get loreChangeApproved;

  /// No description provided for @loreChangeRejected.
  ///
  /// In en, this message translates to:
  /// **'Rejected'**
  String get loreChangeRejected;

  /// No description provided for @loreChangeDrafted.
  ///
  /// In en, this message translates to:
  /// **'Drafted from a comparison'**
  String get loreChangeDrafted;

  /// No description provided for @loreScopeLabel.
  ///
  /// In en, this message translates to:
  /// **'Boundary'**
  String get loreScopeLabel;

  /// No description provided for @loreScopePersonal.
  ///
  /// In en, this message translates to:
  /// **'Personal'**
  String get loreScopePersonal;

  /// No description provided for @loreScopeProject.
  ///
  /// In en, this message translates to:
  /// **'Project'**
  String get loreScopeProject;

  /// No description provided for @loreScopeOrg.
  ///
  /// In en, this message translates to:
  /// **'Organization'**
  String get loreScopeOrg;

  /// No description provided for @loreScopeFinter.
  ///
  /// In en, this message translates to:
  /// **'Finter branch'**
  String get loreScopeFinter;

  /// No description provided for @loreScopeEmbassy.
  ///
  /// In en, this message translates to:
  /// **'Embassy'**
  String get loreScopeEmbassy;

  /// No description provided for @loreScopeRefProject.
  ///
  /// In en, this message translates to:
  /// **'Project number'**
  String get loreScopeRefProject;

  /// No description provided for @loreScopeRefFinter.
  ///
  /// In en, this message translates to:
  /// **'Branch (business:<id>/branch:<id>)'**
  String get loreScopeRefFinter;

  /// No description provided for @loreScopeRefEmbassy.
  ///
  /// In en, this message translates to:
  /// **'Node address'**
  String get loreScopeRefEmbassy;

  /// No description provided for @loreScopeHintEmbassy.
  ///
  /// In en, this message translates to:
  /// **'Only approved Embassy deliveries are written here.'**
  String get loreScopeHintEmbassy;

  /// No description provided for @loreCreateFailed.
  ///
  /// In en, this message translates to:
  /// **'The knowledge base could not be created'**
  String get loreCreateFailed;

  /// No description provided for @loreCompareStatements.
  ///
  /// In en, this message translates to:
  /// **'Compare statements'**
  String get loreCompareStatements;

  /// No description provided for @gmProjectLoreBaseLabel.
  ///
  /// In en, this message translates to:
  /// **'Knowledge Base (Lore)'**
  String get gmProjectLoreBaseLabel;

  /// No description provided for @gmProjectToolsetsHeading.
  ///
  /// In en, this message translates to:
  /// **'MCP Toolsets'**
  String get gmProjectToolsetsHeading;

  /// No description provided for @gmProjectNoToolsets.
  ///
  /// In en, this message translates to:
  /// **'No MCP Toolsets available'**
  String get gmProjectNoToolsets;

  /// No description provided for @gmProjectsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No projects created yet'**
  String get gmProjectsEmpty;

  /// No description provided for @gmPlanActionPlan.
  ///
  /// In en, this message translates to:
  /// **'ACTION PLAN'**
  String get gmPlanActionPlan;

  /// No description provided for @gmPlanOwners.
  ///
  /// In en, this message translates to:
  /// **'OWNER ASSIGNMENTS'**
  String get gmPlanOwners;

  /// No description provided for @gmPlanRisks.
  ///
  /// In en, this message translates to:
  /// **'IDENTIFIED RISKS'**
  String get gmPlanRisks;

  /// No description provided for @gmPlanSuccess.
  ///
  /// In en, this message translates to:
  /// **'SUCCESS CRITERIA'**
  String get gmPlanSuccess;

  /// No description provided for @gmPlanExplain.
  ///
  /// In en, this message translates to:
  /// **'PLAN & EXPLAINABILITY'**
  String get gmPlanExplain;

  /// No description provided for @commonCountInParens.
  ///
  /// In en, this message translates to:
  /// **'({count})'**
  String commonCountInParens(int count);

  /// No description provided for @commonHashId.
  ///
  /// In en, this message translates to:
  /// **'#{id}'**
  String commonHashId(int id);

  /// No description provided for @loreBindingSettings.
  ///
  /// In en, this message translates to:
  /// **'Mode: {mode} · Priority: {priority} · Top-K: {topK}'**
  String loreBindingSettings(String mode, int priority, int topK);

  /// No description provided for @loreSnapshotRow.
  ///
  /// In en, this message translates to:
  /// **'#{id} · {title}'**
  String loreSnapshotRow(int id, String title);

  /// No description provided for @loreSavedSourcesNumbered.
  ///
  /// In en, this message translates to:
  /// **'Saved comparisons · #{id}'**
  String loreSavedSourcesNumbered(int id);

  /// No description provided for @loreOriginRatio.
  ///
  /// In en, this message translates to:
  /// **'Distinct origins / selected sources · {origins} / {total}'**
  String loreOriginRatio(int origins, int total);

  /// No description provided for @workspaceAccessTitle.
  ///
  /// In en, this message translates to:
  /// **'Choose a workspace'**
  String get workspaceAccessTitle;

  /// No description provided for @workspaceAccessRetry.
  ///
  /// In en, this message translates to:
  /// **'Try again'**
  String get workspaceAccessRetry;

  /// No description provided for @workspaceAccessUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Workspace access could not be loaded.'**
  String get workspaceAccessUnavailable;

  /// No description provided for @workspaceAccessNoProduct.
  ///
  /// In en, this message translates to:
  /// **'No products assigned'**
  String get workspaceAccessNoProduct;

  /// No description provided for @workspaceAccessPersonal.
  ///
  /// In en, this message translates to:
  /// **'Create personal workspace'**
  String get workspaceAccessPersonal;

  /// No description provided for @workspaceAccessOrganization.
  ///
  /// In en, this message translates to:
  /// **'Create organization'**
  String get workspaceAccessOrganization;

  /// No description provided for @workspaceAccessName.
  ///
  /// In en, this message translates to:
  /// **'Organization name'**
  String get workspaceAccessName;

  /// No description provided for @workspaceAccessInvite.
  ///
  /// In en, this message translates to:
  /// **'Accept workspace invitation'**
  String get workspaceAccessInvite;

  /// No description provided for @workspaceAccessToken.
  ///
  /// In en, this message translates to:
  /// **'Invitation code'**
  String get workspaceAccessToken;

  /// No description provided for @workspaceAccessActionFailed.
  ///
  /// In en, this message translates to:
  /// **'The workspace request could not be completed.'**
  String get workspaceAccessActionFailed;

  /// No description provided for @workspaceAccessContinue.
  ///
  /// In en, this message translates to:
  /// **'Continue'**
  String get workspaceAccessContinue;

  /// No description provided for @workspaceAccessCancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get workspaceAccessCancel;

  /// No description provided for @workspaceAccessSignOut.
  ///
  /// In en, this message translates to:
  /// **'Sign out'**
  String get workspaceAccessSignOut;

  /// No description provided for @workspaceAccessSwitch.
  ///
  /// In en, this message translates to:
  /// **'Switch workspace or product'**
  String get workspaceAccessSwitch;

  /// No description provided for @workspaceAccessInitialProduct.
  ///
  /// In en, this message translates to:
  /// **'Initial product'**
  String get workspaceAccessInitialProduct;

  /// No description provided for @agentChatInstance.
  ///
  /// In en, this message translates to:
  /// **'Agent instance'**
  String get agentChatInstance;

  /// No description provided for @agentChatPublished.
  ///
  /// In en, this message translates to:
  /// **'Published agent'**
  String get agentChatPublished;

  /// No description provided for @agentChatCreateInstance.
  ///
  /// In en, this message translates to:
  /// **'Create instance'**
  String get agentChatCreateInstance;

  /// No description provided for @agentChatInstanceUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Agent instances are unavailable.'**
  String get agentChatInstanceUnavailable;

  /// No description provided for @agentChatReviewUpgrade.
  ///
  /// In en, this message translates to:
  /// **'Compare published version'**
  String get agentChatReviewUpgrade;

  /// No description provided for @agentChatUpgradePromptChanged.
  ///
  /// In en, this message translates to:
  /// **'Agent instructions changed.'**
  String get agentChatUpgradePromptChanged;

  /// No description provided for @agentChatUpgradeMetadataChanged.
  ///
  /// In en, this message translates to:
  /// **'The published title or description changed.'**
  String get agentChatUpgradeMetadataChanged;

  /// No description provided for @agentChatUpgradeRequirementsUnknown.
  ///
  /// In en, this message translates to:
  /// **'Tool requirements for the current version are unavailable.'**
  String get agentChatUpgradeRequirementsUnknown;

  /// No description provided for @agentChatUpgradeTools.
  ///
  /// In en, this message translates to:
  /// **'Additional tool requirements'**
  String get agentChatUpgradeTools;

  /// No description provided for @agentChatUpgradeLore.
  ///
  /// In en, this message translates to:
  /// **'Lore bindings unavailable in the copy'**
  String get agentChatUpgradeLore;

  /// No description provided for @agentChatKeepInstance.
  ///
  /// In en, this message translates to:
  /// **'Keep current instance'**
  String get agentChatKeepInstance;

  /// No description provided for @agentChatTryUpgradeCopy.
  ///
  /// In en, this message translates to:
  /// **'Try in a new copy'**
  String get agentChatTryUpgradeCopy;

  /// No description provided for @embassyAgrEyebrow.
  ///
  /// In en, this message translates to:
  /// **'CONTRACTS'**
  String get embassyAgrEyebrow;

  /// No description provided for @embassyAgrHeroTitle.
  ///
  /// In en, this message translates to:
  /// **'Agreements'**
  String get embassyAgrHeroTitle;

  /// No description provided for @embassyAgrHeroSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Which report you share with each partner, and until when.'**
  String get embassyAgrHeroSubtitle;

  /// No description provided for @embassyAgrProposeCta.
  ///
  /// In en, this message translates to:
  /// **'Propose agreement'**
  String get embassyAgrProposeCta;

  /// No description provided for @embassyAgrStatusFulfilled.
  ///
  /// In en, this message translates to:
  /// **'Fulfilled'**
  String get embassyAgrStatusFulfilled;

  /// No description provided for @embassyAgrLifecycleLabel.
  ///
  /// In en, this message translates to:
  /// **'LIFE CYCLE'**
  String get embassyAgrLifecycleLabel;

  /// No description provided for @embassyAgrLifecycleRunLimit.
  ///
  /// In en, this message translates to:
  /// **'run limit reached'**
  String get embassyAgrLifecycleRunLimit;

  /// No description provided for @embassyAgrLifecycleAlso.
  ///
  /// In en, this message translates to:
  /// **'Also: Rejected · Cancelled by mutual consent · Expired'**
  String get embassyAgrLifecycleAlso;

  /// No description provided for @embassyAgrCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 agreement} other{{count} agreements}}'**
  String embassyAgrCount(int count);

  /// No description provided for @embassyAgrColCounterparty.
  ///
  /// In en, this message translates to:
  /// **'Counterparty'**
  String get embassyAgrColCounterparty;

  /// No description provided for @embassyAgrColReport.
  ///
  /// In en, this message translates to:
  /// **'Report'**
  String get embassyAgrColReport;

  /// No description provided for @embassyAgrColUsage.
  ///
  /// In en, this message translates to:
  /// **'Usage'**
  String get embassyAgrColUsage;

  /// No description provided for @embassyAgrColEnds.
  ///
  /// In en, this message translates to:
  /// **'Ends'**
  String get embassyAgrColEnds;

  /// No description provided for @embassyAgrNeedsDecision.
  ///
  /// In en, this message translates to:
  /// **'Needs your decision'**
  String get embassyAgrNeedsDecision;

  /// No description provided for @embassyAgrUsageRuns.
  ///
  /// In en, this message translates to:
  /// **'{used} / {max} runs'**
  String embassyAgrUsageRuns(int used, int max);

  /// No description provided for @embassyAgrIdLabel.
  ///
  /// In en, this message translates to:
  /// **'Agreement ID'**
  String get embassyAgrIdLabel;

  /// No description provided for @embassyAgrTemplateHashLabel.
  ///
  /// In en, this message translates to:
  /// **'Template hash'**
  String get embassyAgrTemplateHashLabel;

  /// No description provided for @embassyAgrTermsHashLabel.
  ///
  /// In en, this message translates to:
  /// **'Terms hash'**
  String get embassyAgrTermsHashLabel;

  /// No description provided for @embassyAgrSuspendedNote.
  ///
  /// In en, this message translates to:
  /// **'On hold because the pairing with this partner was revoked. No report can run; pairing again does not reopen the agreement.'**
  String get embassyAgrSuspendedNote;

  /// No description provided for @embassyAgrColConditions.
  ///
  /// In en, this message translates to:
  /// **'Conditions'**
  String get embassyAgrColConditions;

  /// No description provided for @embassyAgrColState.
  ///
  /// In en, this message translates to:
  /// **'State'**
  String get embassyAgrColState;

  /// No description provided for @embassyAgrFormatJsonSchema.
  ///
  /// In en, this message translates to:
  /// **'JSON Schema'**
  String get embassyAgrFormatJsonSchema;

  /// No description provided for @embassyAgrFormatCsv.
  ///
  /// In en, this message translates to:
  /// **'CSV'**
  String get embassyAgrFormatCsv;

  /// No description provided for @embassyAgrCondLocalShort.
  ///
  /// In en, this message translates to:
  /// **'Local LLM only'**
  String get embassyAgrCondLocalShort;

  /// No description provided for @embassyAgrCondCloudShort.
  ///
  /// In en, this message translates to:
  /// **'Cloud LLM allowed'**
  String get embassyAgrCondCloudShort;

  /// No description provided for @embassyAgrCondApprovalShort.
  ///
  /// In en, this message translates to:
  /// **'Human approval'**
  String get embassyAgrCondApprovalShort;

  /// No description provided for @embassyAgrCondNoPiiShort.
  ///
  /// In en, this message translates to:
  /// **'No personal data'**
  String get embassyAgrCondNoPiiShort;

  /// No description provided for @embassyAgrProposer.
  ///
  /// In en, this message translates to:
  /// **'Proposer'**
  String get embassyAgrProposer;

  /// No description provided for @embassyAgrYouSuffix.
  ///
  /// In en, this message translates to:
  /// **'{name} (you)'**
  String embassyAgrYouSuffix(String name);

  /// No description provided for @embassyAgrTxProposed.
  ///
  /// In en, this message translates to:
  /// **'Proposal transaction'**
  String get embassyAgrTxProposed;

  /// No description provided for @embassyAgrTxAccepted.
  ///
  /// In en, this message translates to:
  /// **'Acceptance transaction'**
  String get embassyAgrTxAccepted;

  /// No description provided for @embassyAgrTxDecision.
  ///
  /// In en, this message translates to:
  /// **'Decision transaction'**
  String get embassyAgrTxDecision;

  /// No description provided for @embassyAgrTxCancelled.
  ///
  /// In en, this message translates to:
  /// **'Cancellation transaction'**
  String get embassyAgrTxCancelled;

  /// No description provided for @embassyAgrTemplateHash.
  ///
  /// In en, this message translates to:
  /// **'templateHash'**
  String get embassyAgrTemplateHash;

  /// No description provided for @embassyAgrCancelMutual.
  ///
  /// In en, this message translates to:
  /// **'Cancel by mutual consent'**
  String get embassyAgrCancelMutual;

  /// No description provided for @embassyAgrReviewDecide.
  ///
  /// In en, this message translates to:
  /// **'Review & decide'**
  String get embassyAgrReviewDecide;

  /// No description provided for @embassyAgrView.
  ///
  /// In en, this message translates to:
  /// **'View agreement'**
  String get embassyAgrView;

  /// No description provided for @embassyAgrPartyRequester.
  ///
  /// In en, this message translates to:
  /// **'Requests the report'**
  String get embassyAgrPartyRequester;

  /// No description provided for @embassyAgrPartyProvider.
  ///
  /// In en, this message translates to:
  /// **'Prepares the report'**
  String get embassyAgrPartyProvider;

  /// No description provided for @embassyAgrReportMissing.
  ///
  /// In en, this message translates to:
  /// **'This node does not have the report content.'**
  String get embassyAgrReportMissing;

  /// No description provided for @embassyAgrTemplateNotVerified.
  ///
  /// In en, this message translates to:
  /// **'The report content does not match the hash in the agreement. Do not sign anything for this agreement.'**
  String get embassyAgrTemplateNotVerified;

  /// No description provided for @embassyAgrFieldsUnknown.
  ///
  /// In en, this message translates to:
  /// **'The template does not list its fields. See its definition under Technical details.'**
  String get embassyAgrFieldsUnknown;

  /// No description provided for @embassyAgrReportKicker.
  ///
  /// In en, this message translates to:
  /// **'Report'**
  String get embassyAgrReportKicker;

  /// No description provided for @embassyAgrColPreparedBy.
  ///
  /// In en, this message translates to:
  /// **'Prepared by'**
  String get embassyAgrColPreparedBy;

  /// No description provided for @embassyAgrColRequestedBy.
  ///
  /// In en, this message translates to:
  /// **'Requested by'**
  String get embassyAgrColRequestedBy;

  /// No description provided for @embassyAgrColValidity.
  ///
  /// In en, this message translates to:
  /// **'Validity'**
  String get embassyAgrColValidity;

  /// No description provided for @embassyAgrColField.
  ///
  /// In en, this message translates to:
  /// **'Field'**
  String get embassyAgrColField;

  /// No description provided for @embassyAgrColType.
  ///
  /// In en, this message translates to:
  /// **'Type'**
  String get embassyAgrColType;

  /// No description provided for @embassyAgrDownloadPdf.
  ///
  /// In en, this message translates to:
  /// **'Download PDF'**
  String get embassyAgrDownloadPdf;

  /// No description provided for @embassyAgrPdfReady.
  ///
  /// In en, this message translates to:
  /// **'{filename} downloaded.'**
  String embassyAgrPdfReady(String filename);

  /// No description provided for @embassyAgrPdfFailed.
  ///
  /// In en, this message translates to:
  /// **'The PDF could not be prepared. Try again.'**
  String get embassyAgrPdfFailed;

  /// No description provided for @embassyPdfPageOutdated.
  ///
  /// In en, this message translates to:
  /// **'A new version may be installed, so the PDF could not be loaded. Refresh the page and try again.'**
  String get embassyPdfPageOutdated;

  /// No description provided for @embassyPdfDate.
  ///
  /// In en, this message translates to:
  /// **'Date'**
  String get embassyPdfDate;

  /// No description provided for @embassyPdfReadingCopy.
  ///
  /// In en, this message translates to:
  /// **'This PDF is a copy for reading. The signed and verified file is the one from \"Download report\".'**
  String get embassyPdfReadingCopy;

  /// No description provided for @embassyAgrRuleNoPii.
  ///
  /// In en, this message translates to:
  /// **'Contains no personal data'**
  String get embassyAgrRuleNoPii;

  /// No description provided for @embassyAgrRulePii.
  ///
  /// In en, this message translates to:
  /// **'May contain personal data'**
  String get embassyAgrRulePii;

  /// No description provided for @embassyAgrRuleLocalOnly.
  ///
  /// In en, this message translates to:
  /// **'Local model only'**
  String get embassyAgrRuleLocalOnly;

  /// No description provided for @embassyAgrRuleLocalNotRequired.
  ///
  /// In en, this message translates to:
  /// **'A local model is not required'**
  String get embassyAgrRuleLocalNotRequired;

  /// No description provided for @embassyAgrRuleNoCloud.
  ///
  /// In en, this message translates to:
  /// **'Cloud models may not be used'**
  String get embassyAgrRuleNoCloud;

  /// No description provided for @embassyAgrRuleCloud.
  ///
  /// In en, this message translates to:
  /// **'Cloud models may be used'**
  String get embassyAgrRuleCloud;

  /// No description provided for @embassyAgrRuleApproval.
  ///
  /// In en, this message translates to:
  /// **'An officer approves every report'**
  String get embassyAgrRuleApproval;

  /// No description provided for @embassyAgrRuleNoApproval.
  ///
  /// In en, this message translates to:
  /// **'No officer approval is needed'**
  String get embassyAgrRuleNoApproval;

  /// No description provided for @embassyAgrRuleMaxBytes.
  ///
  /// In en, this message translates to:
  /// **'Largest report size: {bytes} bytes'**
  String embassyAgrRuleMaxBytes(String bytes);

  /// No description provided for @embassyAgrRuleForbidden.
  ///
  /// In en, this message translates to:
  /// **'May not appear in the report: {fields}'**
  String embassyAgrRuleForbidden(String fields);

  /// No description provided for @embassyAgrRuleMinGroup.
  ///
  /// In en, this message translates to:
  /// **'Smallest group size: {size}'**
  String embassyAgrRuleMinGroup(String size);

  /// No description provided for @embassyAgrRuleTools.
  ///
  /// In en, this message translates to:
  /// **'Tools the report needs: {tools}'**
  String embassyAgrRuleTools(String tools);

  /// No description provided for @embassyAgrFieldRequired.
  ///
  /// In en, this message translates to:
  /// **'Required'**
  String get embassyAgrFieldRequired;

  /// No description provided for @embassyAgrFieldOptional.
  ///
  /// In en, this message translates to:
  /// **'Optional'**
  String get embassyAgrFieldOptional;

  /// No description provided for @embassyAgrTemplateDefinition.
  ///
  /// In en, this message translates to:
  /// **'Template definition'**
  String get embassyAgrTemplateDefinition;

  /// No description provided for @embassyFieldTypeText.
  ///
  /// In en, this message translates to:
  /// **'text'**
  String get embassyFieldTypeText;

  /// No description provided for @embassyFieldTypeDate.
  ///
  /// In en, this message translates to:
  /// **'date'**
  String get embassyFieldTypeDate;

  /// No description provided for @embassyFieldTypeInteger.
  ///
  /// In en, this message translates to:
  /// **'whole number'**
  String get embassyFieldTypeInteger;

  /// No description provided for @embassyFieldTypeNumber.
  ///
  /// In en, this message translates to:
  /// **'number'**
  String get embassyFieldTypeNumber;

  /// No description provided for @embassyFieldTypeBoolean.
  ///
  /// In en, this message translates to:
  /// **'yes/no'**
  String get embassyFieldTypeBoolean;

  /// No description provided for @embassyFieldTypeList.
  ///
  /// In en, this message translates to:
  /// **'list'**
  String get embassyFieldTypeList;

  /// No description provided for @embassyFieldTypeGroup.
  ///
  /// In en, this message translates to:
  /// **'group'**
  String get embassyFieldTypeGroup;

  /// No description provided for @embassyFieldTypeListOf.
  ///
  /// In en, this message translates to:
  /// **'list ({type})'**
  String embassyFieldTypeListOf(String type);

  /// No description provided for @embassyAgrReportVerified.
  ///
  /// In en, this message translates to:
  /// **'{id} verified'**
  String embassyAgrReportVerified(String id);

  /// No description provided for @embassyAgrReportDisputed.
  ///
  /// In en, this message translates to:
  /// **'{id} disputed'**
  String embassyAgrReportDisputed(String id);

  /// No description provided for @embassyAgrReportViolations.
  ///
  /// In en, this message translates to:
  /// **'{id} violations'**
  String embassyAgrReportViolations(String id);

  /// No description provided for @embassyAgrHashMismatchReceipt.
  ///
  /// In en, this message translates to:
  /// **'Hash mismatch on receipt'**
  String get embassyAgrHashMismatchReceipt;

  /// No description provided for @embassyAgrCopied.
  ///
  /// In en, this message translates to:
  /// **'Copied to clipboard'**
  String get embassyAgrCopied;

  /// No description provided for @embassyAgrOpenExplorerTooltip.
  ///
  /// In en, this message translates to:
  /// **'Open transaction on Monad Explorer'**
  String get embassyAgrOpenExplorerTooltip;

  /// No description provided for @embassyAgrCopyHashTooltip.
  ///
  /// In en, this message translates to:
  /// **'Copy full hash'**
  String get embassyAgrCopyHashTooltip;

  /// No description provided for @embassyProposeModalTitle.
  ///
  /// In en, this message translates to:
  /// **'Propose a report agreement'**
  String get embassyProposeModalTitle;

  /// No description provided for @embassyProposeStepTemplateShort.
  ///
  /// In en, this message translates to:
  /// **'Template'**
  String get embassyProposeStepTemplateShort;

  /// No description provided for @embassyProposeTrustedPeer.
  ///
  /// In en, this message translates to:
  /// **'Trusted peer'**
  String get embassyProposeTrustedPeer;

  /// No description provided for @embassyProposeValidUntilLabel.
  ///
  /// In en, this message translates to:
  /// **'Valid until'**
  String get embassyProposeValidUntilLabel;

  /// No description provided for @embassyProposeValidUntilHint.
  ///
  /// In en, this message translates to:
  /// **'YYYY-MM-DD'**
  String get embassyProposeValidUntilHint;

  /// No description provided for @embassyProposePickDateTooltip.
  ///
  /// In en, this message translates to:
  /// **'Pick date'**
  String get embassyProposePickDateTooltip;

  /// No description provided for @embassyProposeEgressTitle.
  ///
  /// In en, this message translates to:
  /// **'EGRESS PROTECTION'**
  String get embassyProposeEgressTitle;

  /// No description provided for @embassyProposeLocalLlmTitle.
  ///
  /// In en, this message translates to:
  /// **'Local LLM only'**
  String get embassyProposeLocalLlmTitle;

  /// No description provided for @embassyProposeLocalLlmDesc.
  ///
  /// In en, this message translates to:
  /// **'No cloud fallback on the provider node.'**
  String get embassyProposeLocalLlmDesc;

  /// No description provided for @embassyProposeHumanApprovalTitle.
  ///
  /// In en, this message translates to:
  /// **'Human approval before every delivery'**
  String get embassyProposeHumanApprovalTitle;

  /// No description provided for @embassyProposeHumanApprovalDesc.
  ///
  /// In en, this message translates to:
  /// **'An officer signs each report with their wallet.'**
  String get embassyProposeHumanApprovalDesc;

  /// No description provided for @embassyProposeFilterPiiTitle.
  ///
  /// In en, this message translates to:
  /// **'Filter personal data patterns'**
  String get embassyProposeFilterPiiTitle;

  /// No description provided for @embassyProposeFilterPiiDesc.
  ///
  /// In en, this message translates to:
  /// **'E-mail, phone, IBAN and national ID are rejected by the validator.'**
  String get embassyProposeFilterPiiDesc;

  /// No description provided for @embassyProposeAdvancedToggle.
  ///
  /// In en, this message translates to:
  /// **'Advanced egress limits'**
  String get embassyProposeAdvancedToggle;

  /// No description provided for @embassyProposeContinueTerms.
  ///
  /// In en, this message translates to:
  /// **'Continue to terms'**
  String get embassyProposeContinueTerms;

  /// No description provided for @embassyProposeContinueReview.
  ///
  /// In en, this message translates to:
  /// **'Continue to review'**
  String get embassyProposeContinueReview;

  /// No description provided for @embassyProposeContinueSign.
  ///
  /// In en, this message translates to:
  /// **'Continue to signing'**
  String get embassyProposeContinueSign;

  /// No description provided for @embassyProposeHashExplain.
  ///
  /// In en, this message translates to:
  /// **'Hashes are tamper-proof fingerprints: templateHash locks the report structure and termsHash locks your dates, run limit, and egress rules so neither node can alter them silently.'**
  String get embassyProposeHashExplain;

  /// No description provided for @embassyProposeValidDateError.
  ///
  /// In en, this message translates to:
  /// **'Enter a future date as YYYY-MM-DD and a positive run limit.'**
  String get embassyProposeValidDateError;

  /// No description provided for @embassyProposeCloseTooltip.
  ///
  /// In en, this message translates to:
  /// **'Close'**
  String get embassyProposeCloseTooltip;

  /// No description provided for @embassyReviewTitle.
  ///
  /// In en, this message translates to:
  /// **'Review incoming agreement'**
  String get embassyReviewTitle;

  /// No description provided for @embassyReviewProposedBy.
  ///
  /// In en, this message translates to:
  /// **'Proposed by'**
  String get embassyReviewProposedBy;

  /// No description provided for @embassyReviewProposedOn.
  ///
  /// In en, this message translates to:
  /// **'Proposed on'**
  String get embassyReviewProposedOn;

  /// No description provided for @embassyReviewTemplateCard.
  ///
  /// In en, this message translates to:
  /// **'Template'**
  String get embassyReviewTemplateCard;

  /// No description provided for @embassyReviewTemplateMismatch.
  ///
  /// In en, this message translates to:
  /// **'The template hash could not be verified.'**
  String get embassyReviewTemplateMismatch;

  /// No description provided for @embassyReviewEgressPolicy.
  ///
  /// In en, this message translates to:
  /// **'Egress policy'**
  String get embassyReviewEgressPolicy;

  /// No description provided for @embassyReviewTxPendingOnMonad.
  ///
  /// In en, this message translates to:
  /// **'Proposal tx pending'**
  String get embassyReviewTxPendingOnMonad;

  /// No description provided for @embassyReviewHashMismatchLock.
  ///
  /// In en, this message translates to:
  /// **'TERMS_MISMATCH detected — decision buttons are locked to protect your node.'**
  String get embassyReviewHashMismatchLock;

  /// No description provided for @embassyReviewRejectLabel.
  ///
  /// In en, this message translates to:
  /// **'Rejection reason (optional)'**
  String get embassyReviewRejectLabel;

  /// No description provided for @embassyReviewRejectHint.
  ///
  /// In en, this message translates to:
  /// **'Explain which terms are not acceptable'**
  String get embassyReviewRejectHint;

  /// No description provided for @embassyReviewSignAccept.
  ///
  /// In en, this message translates to:
  /// **'Sign and accept'**
  String get embassyReviewSignAccept;

  /// No description provided for @embassyReviewCancelStep.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get embassyReviewCancelStep;

  /// No description provided for @embassyReviewSendChange.
  ///
  /// In en, this message translates to:
  /// **'Send change request'**
  String get embassyReviewSendChange;

  /// No description provided for @embassyNodeSideRequester.
  ///
  /// In en, this message translates to:
  /// **'Requester'**
  String get embassyNodeSideRequester;

  /// No description provided for @embassyNodeSideProvider.
  ///
  /// In en, this message translates to:
  /// **'Provider'**
  String get embassyNodeSideProvider;

  /// No description provided for @embassyNodeSideBoth.
  ///
  /// In en, this message translates to:
  /// **'Requester and provider'**
  String get embassyNodeSideBoth;

  /// No description provided for @embassyAppDecisionLede.
  ///
  /// In en, this message translates to:
  /// **'Approving signs this report; the node then writes its hash on chain and sends it.'**
  String get embassyAppDecisionLede;

  /// No description provided for @embassyAppDecisionLedeTo.
  ///
  /// In en, this message translates to:
  /// **'Approving signs this report; the node then writes its hash on chain and sends it to {organisation}.'**
  String embassyAppDecisionLedeTo(String organisation);

  /// No description provided for @embassyTechnicalDetails.
  ///
  /// In en, this message translates to:
  /// **'Technical details'**
  String get embassyTechnicalDetails;

  /// No description provided for @embassyAppRawContent.
  ///
  /// In en, this message translates to:
  /// **'Raw content'**
  String get embassyAppRawContent;

  /// No description provided for @embassyAppReportSection.
  ///
  /// In en, this message translates to:
  /// **'Report'**
  String get embassyAppReportSection;

  /// No description provided for @embassyAppRecipient.
  ///
  /// In en, this message translates to:
  /// **'Recipient'**
  String get embassyAppRecipient;

  /// No description provided for @embassySignStatement.
  ///
  /// In en, this message translates to:
  /// **'You are signing: {what}'**
  String embassySignStatement(String what);

  /// No description provided for @embassyPathRunning.
  ///
  /// In en, this message translates to:
  /// **'Agent is working'**
  String get embassyPathRunning;

  /// No description provided for @embassyPathRan.
  ///
  /// In en, this message translates to:
  /// **'Ran'**
  String get embassyPathRan;

  /// No description provided for @embassyPathChecked.
  ///
  /// In en, this message translates to:
  /// **'Checked'**
  String get embassyPathChecked;

  /// No description provided for @embassyPathApproved.
  ///
  /// In en, this message translates to:
  /// **'Approved'**
  String get embassyPathApproved;

  /// No description provided for @embassyPathOnChain.
  ///
  /// In en, this message translates to:
  /// **'On chain'**
  String get embassyPathOnChain;

  /// No description provided for @embassyPathDelivered.
  ///
  /// In en, this message translates to:
  /// **'Reached the recipient'**
  String get embassyPathDelivered;

  /// No description provided for @embassyPathWaitingOfficer.
  ///
  /// In en, this message translates to:
  /// **'Waiting for the Officer’s decision.'**
  String get embassyPathWaitingOfficer;

  /// No description provided for @embassyPathGoToApproval.
  ///
  /// In en, this message translates to:
  /// **'Go to approval'**
  String get embassyPathGoToApproval;

  /// No description provided for @embassyAuditSearch.
  ///
  /// In en, this message translates to:
  /// **'Search entries'**
  String get embassyAuditSearch;

  /// No description provided for @embassyAuditSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search event, wallet, ID or hash'**
  String get embassyAuditSearchHint;

  /// No description provided for @embassyAuditAllEvents.
  ///
  /// In en, this message translates to:
  /// **'All events'**
  String get embassyAuditAllEvents;

  /// No description provided for @embassyAuditActorHint.
  ///
  /// In en, this message translates to:
  /// **'Wallet address'**
  String get embassyAuditActorHint;

  /// No description provided for @embassyAuditDate.
  ///
  /// In en, this message translates to:
  /// **'Date'**
  String get embassyAuditDate;

  /// No description provided for @embassyAuditAllTime.
  ///
  /// In en, this message translates to:
  /// **'All time'**
  String get embassyAuditAllTime;

  /// No description provided for @embassyAuditToday.
  ///
  /// In en, this message translates to:
  /// **'Today'**
  String get embassyAuditToday;

  /// No description provided for @embassyAuditLastDays.
  ///
  /// In en, this message translates to:
  /// **'Last {days} days'**
  String embassyAuditLastDays(int days);

  /// No description provided for @embassyAuditCustomRange.
  ///
  /// In en, this message translates to:
  /// **'Custom range'**
  String get embassyAuditCustomRange;

  /// No description provided for @embassyAuditFiltersCount.
  ///
  /// In en, this message translates to:
  /// **'Filters ({count})'**
  String embassyAuditFiltersCount(int count);

  /// No description provided for @embassyAuditNoMatch.
  ///
  /// In en, this message translates to:
  /// **'No entries found for “{query}”'**
  String embassyAuditNoMatch(String query);

  /// No description provided for @embassyAuditNoMatchInside.
  ///
  /// In en, this message translates to:
  /// **'The search only looks inside the selected filters.'**
  String get embassyAuditNoMatchInside;

  /// No description provided for @embassyAuditNoMatchHint.
  ///
  /// In en, this message translates to:
  /// **'Try another search or filter.'**
  String get embassyAuditNoMatchHint;

  /// No description provided for @embassyAuditTime.
  ///
  /// In en, this message translates to:
  /// **'Time'**
  String get embassyAuditTime;

  /// No description provided for @embassyAuditNumber.
  ///
  /// In en, this message translates to:
  /// **'No.'**
  String get embassyAuditNumber;

  /// No description provided for @embassyAuditFilterByActor.
  ///
  /// In en, this message translates to:
  /// **'Filter by this actor'**
  String get embassyAuditFilterByActor;

  /// No description provided for @embassyAuditExportNote.
  ///
  /// In en, this message translates to:
  /// **'Exports the entries that match the filters.'**
  String get embassyAuditExportNote;

  /// No description provided for @embassyAuditNotVerified.
  ///
  /// In en, this message translates to:
  /// **'Hash chain enabled. Not verified in this session.'**
  String get embassyAuditNotVerified;

  /// No description provided for @embassyAuditLastCheck.
  ///
  /// In en, this message translates to:
  /// **'Last check: {time}, {result}'**
  String embassyAuditLastCheck(String time, String result);

  /// No description provided for @embassyAuditShortOk.
  ///
  /// In en, this message translates to:
  /// **'{count} entries, intact'**
  String embassyAuditShortOk(int count);

  /// No description provided for @embassyAuditShortPartial.
  ///
  /// In en, this message translates to:
  /// **'{count} entries, partly verified'**
  String embassyAuditShortPartial(int count);

  /// No description provided for @embassyAuditShortBroken.
  ///
  /// In en, this message translates to:
  /// **'entry #{idx} is broken'**
  String embassyAuditShortBroken(int idx);

  /// No description provided for @embassyAuditShortMismatch.
  ///
  /// In en, this message translates to:
  /// **'the log differs from the chain'**
  String get embassyAuditShortMismatch;

  /// No description provided for @embassyAuditOpenReport.
  ///
  /// In en, this message translates to:
  /// **'Open report'**
  String get embassyAuditOpenReport;

  /// No description provided for @embassyAuditReportTitle.
  ///
  /// In en, this message translates to:
  /// **'Integrity report'**
  String get embassyAuditReportTitle;

  /// No description provided for @embassyAuditReportOk.
  ///
  /// In en, this message translates to:
  /// **'Verified'**
  String get embassyAuditReportOk;

  /// No description provided for @embassyAuditReportOkLead.
  ///
  /// In en, this message translates to:
  /// **'The entries have not been changed since they were written.'**
  String get embassyAuditReportOkLead;

  /// No description provided for @embassyAuditReportPartial.
  ///
  /// In en, this message translates to:
  /// **'Partly verified'**
  String get embassyAuditReportPartial;

  /// No description provided for @embassyAuditReportPartialLead.
  ///
  /// In en, this message translates to:
  /// **'The local entries are consistent, but the comparison with the chain could not be completed.'**
  String get embassyAuditReportPartialLead;

  /// No description provided for @embassyAuditReportBroken.
  ///
  /// In en, this message translates to:
  /// **'Tampering found'**
  String get embassyAuditReportBroken;

  /// No description provided for @embassyAuditReportBrokenLead.
  ///
  /// In en, this message translates to:
  /// **'The chain breaks at entry #{idx}. The entry may have been changed after it was written.'**
  String embassyAuditReportBrokenLead(int idx);

  /// No description provided for @embassyAuditReportMismatch.
  ///
  /// In en, this message translates to:
  /// **'Mismatch found'**
  String get embassyAuditReportMismatch;

  /// No description provided for @embassyAuditReportMismatchLead.
  ///
  /// In en, this message translates to:
  /// **'The local entries are consistent with each other but differ from the chain.'**
  String get embassyAuditReportMismatchLead;

  /// No description provided for @embassyAuditReportNode.
  ///
  /// In en, this message translates to:
  /// **'Node'**
  String get embassyAuditReportNode;

  /// No description provided for @embassyAuditReportBy.
  ///
  /// In en, this message translates to:
  /// **'Verified by'**
  String get embassyAuditReportBy;

  /// No description provided for @embassyAuditReportChecked.
  ///
  /// In en, this message translates to:
  /// **'Entries checked'**
  String get embassyAuditReportChecked;

  /// No description provided for @embassyAuditReportResult.
  ///
  /// In en, this message translates to:
  /// **'Result'**
  String get embassyAuditReportResult;

  /// No description provided for @embassyAuditReportUnsigned.
  ///
  /// In en, this message translates to:
  /// **'This report is not signed. Export the entries for signed evidence.'**
  String get embassyAuditReportUnsigned;

  /// No description provided for @embassyAuditCheckSound.
  ///
  /// In en, this message translates to:
  /// **'Intact'**
  String get embassyAuditCheckSound;

  /// No description provided for @embassyAuditCheckSoundText.
  ///
  /// In en, this message translates to:
  /// **'Each of the {count} entries links to the one before it.'**
  String embassyAuditCheckSoundText(int count);

  /// No description provided for @embassyAuditCheckBreaks.
  ///
  /// In en, this message translates to:
  /// **'Breaks at #{idx}'**
  String embassyAuditCheckBreaks(int idx);

  /// No description provided for @embassyAuditCheckSoundBefore.
  ///
  /// In en, this message translates to:
  /// **'The {count} entries before it are intact.'**
  String embassyAuditCheckSoundBefore(int count);

  /// No description provided for @embassyAuditCheckAnchor.
  ///
  /// In en, this message translates to:
  /// **'On-chain record'**
  String get embassyAuditCheckAnchor;

  /// No description provided for @embassyAuditCheckEvents.
  ///
  /// In en, this message translates to:
  /// **'On-chain events'**
  String get embassyAuditCheckEvents;

  /// No description provided for @embassyAuditCheckMatches.
  ///
  /// In en, this message translates to:
  /// **'Matches'**
  String get embassyAuditCheckMatches;

  /// No description provided for @embassyAuditCheckDiffers.
  ///
  /// In en, this message translates to:
  /// **'Differs'**
  String get embassyAuditCheckDiffers;

  /// No description provided for @embassyAuditCheckNotDone.
  ///
  /// In en, this message translates to:
  /// **'Not compared'**
  String get embassyAuditCheckNotDone;

  /// No description provided for @embassyAuditCheckNoChain.
  ///
  /// In en, this message translates to:
  /// **'This node is not connected to a chain.'**
  String get embassyAuditCheckNoChain;

  /// No description provided for @embassyAuditCheckEventsMatch.
  ///
  /// In en, this message translates to:
  /// **'All finalised events match the log.'**
  String get embassyAuditCheckEventsMatch;

  /// No description provided for @embassyAuditCheckEventsDiffer.
  ///
  /// In en, this message translates to:
  /// **'Some finalised events do not match the log.'**
  String get embassyAuditCheckEventsDiffer;

  /// No description provided for @embassyAuditCheckEventsOpen.
  ///
  /// In en, this message translates to:
  /// **'The finalised events could not be compared yet.'**
  String get embassyAuditCheckEventsOpen;

  /// No description provided for @embassyAuditGoBroken.
  ///
  /// In en, this message translates to:
  /// **'Go to the broken entry'**
  String get embassyAuditGoBroken;

  /// No description provided for @embassyAuditBrokenMissing.
  ///
  /// In en, this message translates to:
  /// **'Entry #{idx} is missing from the log.'**
  String embassyAuditBrokenMissing(int idx);

  /// No description provided for @embassyAuditPrevOwnHash.
  ///
  /// In en, this message translates to:
  /// **'Hash of entry #{idx}'**
  String embassyAuditPrevOwnHash(int idx);

  /// No description provided for @embassyAuditPrevExpected.
  ///
  /// In en, this message translates to:
  /// **'Previous hash written in entry #{idx}'**
  String embassyAuditPrevExpected(int idx);

  /// No description provided for @embassyAuditLinkBroken.
  ///
  /// In en, this message translates to:
  /// **'These two must be equal. The chain breaks here.'**
  String get embassyAuditLinkBroken;

  /// No description provided for @embassyAuditLinkHolds.
  ///
  /// In en, this message translates to:
  /// **'The link to the previous entry holds. This entry’s content no longer matches its own hash or its on-chain record.'**
  String get embassyAuditLinkHolds;

  /// No description provided for @embassyPathCheckedNext.
  ///
  /// In en, this message translates to:
  /// **'Checks'**
  String get embassyPathCheckedNext;

  /// No description provided for @embassyPathApprovedNext.
  ///
  /// In en, this message translates to:
  /// **'Approval'**
  String get embassyPathApprovedNext;

  /// No description provided for @embassyPathOnChainNext.
  ///
  /// In en, this message translates to:
  /// **'Chain record'**
  String get embassyPathOnChainNext;

  /// No description provided for @embassyPathDeliveredNext.
  ///
  /// In en, this message translates to:
  /// **'Delivery'**
  String get embassyPathDeliveredNext;

  /// No description provided for @embassyRunLiveEmpty.
  ///
  /// In en, this message translates to:
  /// **'Steps appear here as the agent works.'**
  String get embassyRunLiveEmpty;

  /// No description provided for @embassyNotificationsAReportAwaitsYourApproval.
  ///
  /// In en, this message translates to:
  /// **'A report awaits your approval'**
  String get embassyNotificationsAReportAwaitsYourApproval;

  /// No description provided for @embassyNotificationsReportStillWaiting.
  ///
  /// In en, this message translates to:
  /// **'A report is still waiting for your approval'**
  String get embassyNotificationsReportStillWaiting;

  /// No description provided for @embassyNotificationsOpenItToSign.
  ///
  /// In en, this message translates to:
  /// **'Open it to sign.'**
  String get embassyNotificationsOpenItToSign;

  /// No description provided for @embassyNotificationsDeliveryStopped.
  ///
  /// In en, this message translates to:
  /// **'Delivery stopped'**
  String get embassyNotificationsDeliveryStopped;

  /// No description provided for @embassyNotificationsHashMismatch.
  ///
  /// In en, this message translates to:
  /// **'The report no longer matches its approved hash.'**
  String get embassyNotificationsHashMismatch;

  /// No description provided for @embassyNotificationsNotDelivered.
  ///
  /// In en, this message translates to:
  /// **'Not delivered'**
  String get embassyNotificationsNotDelivered;

  /// No description provided for @embassyNotificationsPeerUnavailable.
  ///
  /// In en, this message translates to:
  /// **'The peer node could not be reached. It can be retried.'**
  String get embassyNotificationsPeerUnavailable;

  /// No description provided for @embassyNotificationsReceivedReportDisputed.
  ///
  /// In en, this message translates to:
  /// **'Received report disputed'**
  String get embassyNotificationsReceivedReportDisputed;

  /// No description provided for @embassyNotificationsTheContentDoesNotMatchTheHashOnChain.
  ///
  /// In en, this message translates to:
  /// **'The content does not match the hash on chain.'**
  String get embassyNotificationsTheContentDoesNotMatchTheHashOnChain;

  /// No description provided for @embassyNotificationsReceivedReportHasViolations.
  ///
  /// In en, this message translates to:
  /// **'Received report has violations'**
  String get embassyNotificationsReceivedReportHasViolations;

  /// No description provided for @embassyNotificationsSomeFieldsBreakTheSchema.
  ///
  /// In en, this message translates to:
  /// **'Some fields break the schema.'**
  String get embassyNotificationsSomeFieldsBreakTheSchema;

  /// No description provided for @embassyNotificationsNewReportVerified.
  ///
  /// In en, this message translates to:
  /// **'New report verified'**
  String get embassyNotificationsNewReportVerified;

  /// No description provided for @embassyNotificationsNewReportReceived.
  ///
  /// In en, this message translates to:
  /// **'New report received'**
  String get embassyNotificationsNewReportReceived;

  /// No description provided for @embassyNotificationsAJobAwaitsYourApproval.
  ///
  /// In en, this message translates to:
  /// **'A job awaits your approval'**
  String get embassyNotificationsAJobAwaitsYourApproval;

  /// No description provided for @embassyNotificationsRemoteJobCompleted.
  ///
  /// In en, this message translates to:
  /// **'Remote job completed'**
  String get embassyNotificationsRemoteJobCompleted;

  /// No description provided for @embassyNotificationsRemoteJobRejected.
  ///
  /// In en, this message translates to:
  /// **'Remote job rejected'**
  String get embassyNotificationsRemoteJobRejected;

  /// No description provided for @embassyNotificationsRemoteJobExpired.
  ///
  /// In en, this message translates to:
  /// **'Remote job expired'**
  String get embassyNotificationsRemoteJobExpired;

  /// No description provided for @embassyNotificationsJobFailed.
  ///
  /// In en, this message translates to:
  /// **'Job failed'**
  String get embassyNotificationsJobFailed;

  /// No description provided for @embassyNotificationsNewAgreementProposal.
  ///
  /// In en, this message translates to:
  /// **'New agreement proposal'**
  String get embassyNotificationsNewAgreementProposal;

  /// No description provided for @embassyNotificationsAgreementIsActive.
  ///
  /// In en, this message translates to:
  /// **'Agreement is active'**
  String get embassyNotificationsAgreementIsActive;

  /// No description provided for @embassyNotificationsAgreementTermsDoNotMatch.
  ///
  /// In en, this message translates to:
  /// **'Agreement terms do not match'**
  String get embassyNotificationsAgreementTermsDoNotMatch;

  /// No description provided for @embassyNotificationsAgreementChangeRequested.
  ///
  /// In en, this message translates to:
  /// **'Agreement change requested'**
  String get embassyNotificationsAgreementChangeRequested;

  /// No description provided for @embassyNotificationsAgreementCancellationRequested.
  ///
  /// In en, this message translates to:
  /// **'Agreement cancellation requested'**
  String get embassyNotificationsAgreementCancellationRequested;

  /// No description provided for @embassyNotificationsAgreementUpdated.
  ///
  /// In en, this message translates to:
  /// **'Agreement updated'**
  String get embassyNotificationsAgreementUpdated;

  /// No description provided for @embassyNotificationsNewPairingRequest.
  ///
  /// In en, this message translates to:
  /// **'New pairing request'**
  String get embassyNotificationsNewPairingRequest;

  /// No description provided for @embassyNotificationsPairingComplete.
  ///
  /// In en, this message translates to:
  /// **'Pairing complete'**
  String get embassyNotificationsPairingComplete;

  /// No description provided for @embassyNotificationsPairingRejected.
  ///
  /// In en, this message translates to:
  /// **'Pairing rejected'**
  String get embassyNotificationsPairingRejected;

  /// No description provided for @embassyNotificationsPairingRemoved.
  ///
  /// In en, this message translates to:
  /// **'Pairing removed'**
  String get embassyNotificationsPairingRemoved;

  /// No description provided for @embassyNotificationsPairingRequestExpired.
  ///
  /// In en, this message translates to:
  /// **'Pairing request expired'**
  String get embassyNotificationsPairingRequestExpired;

  /// No description provided for @embassyNotificationsPairingUpdated.
  ///
  /// In en, this message translates to:
  /// **'Pairing updated'**
  String get embassyNotificationsPairingUpdated;

  /// No description provided for @embassyNotificationsNewToolLinkProposal.
  ///
  /// In en, this message translates to:
  /// **'New tool link proposal'**
  String get embassyNotificationsNewToolLinkProposal;

  /// No description provided for @embassyNotificationsCounterOfferOnAToolLink.
  ///
  /// In en, this message translates to:
  /// **'Counter-offer on a tool link'**
  String get embassyNotificationsCounterOfferOnAToolLink;

  /// No description provided for @embassyNotificationsToolLinkIsActive.
  ///
  /// In en, this message translates to:
  /// **'Tool link is active'**
  String get embassyNotificationsToolLinkIsActive;

  /// No description provided for @embassyNotificationsToolLinkRejected.
  ///
  /// In en, this message translates to:
  /// **'Tool link rejected'**
  String get embassyNotificationsToolLinkRejected;

  /// No description provided for @embassyNotificationsToolLinkRemoved.
  ///
  /// In en, this message translates to:
  /// **'Tool link removed'**
  String get embassyNotificationsToolLinkRemoved;

  /// No description provided for @embassyNotificationsToolLinkUpdated.
  ///
  /// In en, this message translates to:
  /// **'Tool link updated'**
  String get embassyNotificationsToolLinkUpdated;

  /// No description provided for @embassyNotificationsNodeHealthProblem.
  ///
  /// In en, this message translates to:
  /// **'Node health problem'**
  String get embassyNotificationsNodeHealthProblem;

  /// No description provided for @embassyNotificationsTheModelIsNotResponding.
  ///
  /// In en, this message translates to:
  /// **'The model is not responding.'**
  String get embassyNotificationsTheModelIsNotResponding;

  /// No description provided for @embassyNotificationsTheChainRPCHasAProblem.
  ///
  /// In en, this message translates to:
  /// **'The chain RPC has a problem.'**
  String get embassyNotificationsTheChainRPCHasAProblem;

  /// No description provided for @embassyNotificationsTheAuditLogFailedItsIntegrityCheck.
  ///
  /// In en, this message translates to:
  /// **'The audit log failed its integrity check.'**
  String get embassyNotificationsTheAuditLogFailedItsIntegrityCheck;

  /// No description provided for @embassyNotificationsTheDatabaseIsDown.
  ///
  /// In en, this message translates to:
  /// **'The database is down.'**
  String get embassyNotificationsTheDatabaseIsDown;

  /// No description provided for @embassyNotificationsPeerNodesCannotBeReached.
  ///
  /// In en, this message translates to:
  /// **'Peer nodes cannot be reached.'**
  String get embassyNotificationsPeerNodesCannotBeReached;

  /// No description provided for @embassyNotificationsChainTransactionsAreNotBeingSent.
  ///
  /// In en, this message translates to:
  /// **'Chain transactions are not being sent.'**
  String get embassyNotificationsChainTransactionsAreNotBeingSent;

  /// No description provided for @embassyNotificationsChainEventsAreLaggingBehind.
  ///
  /// In en, this message translates to:
  /// **'Chain events are lagging behind.'**
  String get embassyNotificationsChainEventsAreLaggingBehind;

  /// No description provided for @embassyAgreementsPartnersHelp.
  ///
  /// In en, this message translates to:
  /// **'Paired partner nodes and the Registry directory.'**
  String get embassyAgreementsPartnersHelp;

  /// No description provided for @embassyAgreementsReportTemplates.
  ///
  /// In en, this message translates to:
  /// **'Report templates'**
  String get embassyAgreementsReportTemplates;

  /// No description provided for @embassyAgreementsTemplatesHelp.
  ///
  /// In en, this message translates to:
  /// **'Create, validate, and manage the JSON Schema and CSV templates used in report agreements.'**
  String get embassyAgreementsTemplatesHelp;

  /// No description provided for @embassyApprovalsApprovals.
  ///
  /// In en, this message translates to:
  /// **'Approvals'**
  String get embassyApprovalsApprovals;

  /// No description provided for @embassyApprovalsPending.
  ///
  /// In en, this message translates to:
  /// **'Pending'**
  String get embassyApprovalsPending;

  /// No description provided for @embassyApprovalsApproved.
  ///
  /// In en, this message translates to:
  /// **'Approved'**
  String get embassyApprovalsApproved;

  /// No description provided for @embassyApprovalsRejected.
  ///
  /// In en, this message translates to:
  /// **'Rejected'**
  String get embassyApprovalsRejected;

  /// No description provided for @embassyDashboardActiveAgreements.
  ///
  /// In en, this message translates to:
  /// **'Active agreements'**
  String get embassyDashboardActiveAgreements;

  /// No description provided for @embassyDashboardDelivered.
  ///
  /// In en, this message translates to:
  /// **'Delivered'**
  String get embassyDashboardDelivered;

  /// No description provided for @embassyDashboardReceived.
  ///
  /// In en, this message translates to:
  /// **'Received'**
  String get embassyDashboardReceived;

  /// No description provided for @embassyDashboardActiveOnChain.
  ///
  /// In en, this message translates to:
  /// **'Active on chain'**
  String get embassyDashboardActiveOnChain;

  /// No description provided for @embassyDashboardInCatalogue.
  ///
  /// In en, this message translates to:
  /// **'In catalogue'**
  String get embassyDashboardInCatalogue;

  /// No description provided for @embassyDashboardSentToPeers.
  ///
  /// In en, this message translates to:
  /// **'Sent to peers'**
  String get embassyDashboardSentToPeers;

  /// No description provided for @embassyDashboardVerifiedReports.
  ///
  /// In en, this message translates to:
  /// **'Verified reports'**
  String get embassyDashboardVerifiedReports;

  /// No description provided for @embassyDashboardNeedsReview.
  ///
  /// In en, this message translates to:
  /// **'Needs review'**
  String get embassyDashboardNeedsReview;

  /// No description provided for @embassyDashboardAllClear.
  ///
  /// In en, this message translates to:
  /// **'All clear'**
  String get embassyDashboardAllClear;

  /// No description provided for @embassyDeliveryVerified.
  ///
  /// In en, this message translates to:
  /// **'Verified'**
  String get embassyDeliveryVerified;

  /// No description provided for @embassyDeliveryDisputes.
  ///
  /// In en, this message translates to:
  /// **'Disputes'**
  String get embassyDeliveryDisputes;

  /// No description provided for @embassyDeliveryRetries.
  ///
  /// In en, this message translates to:
  /// **'Retries'**
  String get embassyDeliveryRetries;

  /// No description provided for @embassyDeliverySubtitle.
  ///
  /// In en, this message translates to:
  /// **'Inbound and outbound report deliveries with peer nodes.'**
  String get embassyDeliverySubtitle;

  /// No description provided for @embassyDeliveryInbox.
  ///
  /// In en, this message translates to:
  /// **'Inbox'**
  String get embassyDeliveryInbox;

  /// No description provided for @embassyDeliveryOutbox.
  ///
  /// In en, this message translates to:
  /// **'Outbox'**
  String get embassyDeliveryOutbox;

  /// No description provided for @embassyDeliverySearchLocalLore.
  ///
  /// In en, this message translates to:
  /// **'Search local Lore'**
  String get embassyDeliverySearchLocalLore;

  /// No description provided for @embassyDeliverySearchListedDeliveries.
  ///
  /// In en, this message translates to:
  /// **'Search listed deliveries'**
  String get embassyDeliverySearchListedDeliveries;

  /// No description provided for @embassyDeliveryBackToList.
  ///
  /// In en, this message translates to:
  /// **'Back to list'**
  String get embassyDeliveryBackToList;

  /// No description provided for @embassyDeliveryBackToOutbox.
  ///
  /// In en, this message translates to:
  /// **'Back to outbox'**
  String get embassyDeliveryBackToOutbox;

  /// No description provided for @embassyDungeonMasterUnavailable.
  ///
  /// In en, this message translates to:
  /// **'This node has no AI model. You can read past conversations, but not send new messages.'**
  String get embassyDungeonMasterUnavailable;

  /// No description provided for @embassyDungeonMasterMessageTooLong.
  ///
  /// In en, this message translates to:
  /// **'A message can have at most {messageMax} characters.'**
  String embassyDungeonMasterMessageTooLong(Object messageMax);

  /// No description provided for @embassyDungeonMasterRegenerate.
  ///
  /// In en, this message translates to:
  /// **'Suggest a different team and plan for the same goal.'**
  String get embassyDungeonMasterRegenerate;

  /// No description provided for @embassyDungeonMasterRequestWeekly.
  ///
  /// In en, this message translates to:
  /// **'Plan how to get a weekly stock report from our partner'**
  String get embassyDungeonMasterRequestWeekly;

  /// No description provided for @embassyDungeonMasterPropose.
  ///
  /// In en, this message translates to:
  /// **'Build a team to prepare a new agreement proposal'**
  String get embassyDungeonMasterPropose;

  /// No description provided for @embassyDungeonMasterBuildATeamToCheckTheReportsWeReceive.
  ///
  /// In en, this message translates to:
  /// **'Build a team to check the reports we receive'**
  String get embassyDungeonMasterBuildATeamToCheckTheReportsWeReceive;

  /// No description provided for @embassyDungeonMasterMakeAFollowUpPlanForLateDeliveries.
  ///
  /// In en, this message translates to:
  /// **'Make a follow-up plan for late deliveries'**
  String get embassyDungeonMasterMakeAFollowUpPlanForLateDeliveries;

  /// No description provided for @embassyDungeonMasterProvideWeekly.
  ///
  /// In en, this message translates to:
  /// **'Plan how to provide our partner a weekly stock report'**
  String get embassyDungeonMasterProvideWeekly;

  /// No description provided for @embassyDungeonMasterReview.
  ///
  /// In en, this message translates to:
  /// **'Build a team to review reports before approval'**
  String get embassyDungeonMasterReview;

  /// No description provided for @embassyDungeonMasterAssess.
  ///
  /// In en, this message translates to:
  /// **'Build a team to assess incoming agreement proposals'**
  String get embassyDungeonMasterAssess;

  /// No description provided for @embassyDungeonMasterBuildATeamToDecideWhichDataWeShare.
  ///
  /// In en, this message translates to:
  /// **'Build a team to decide which data we share'**
  String get embassyDungeonMasterBuildATeamToDecideWhichDataWeShare;

  /// No description provided for @embassyDungeonMasterMakeAPlanForChoosingOurFirstPartner.
  ///
  /// In en, this message translates to:
  /// **'Make a plan for choosing our first partner'**
  String get embassyDungeonMasterMakeAPlanForChoosingOurFirstPartner;

  /// No description provided for @embassyDungeonMasterDesign.
  ///
  /// In en, this message translates to:
  /// **'Build a team to design our first report template'**
  String get embassyDungeonMasterDesign;

  /// No description provided for @embassyDungeonMasterPlanAnApprovalProcessForReports.
  ///
  /// In en, this message translates to:
  /// **'Plan an approval process for reports'**
  String get embassyDungeonMasterPlanAnApprovalProcessForReports;

  /// No description provided for @embassyDungeonMasterBuildATeamToGetUsReadyForAnAudit.
  ///
  /// In en, this message translates to:
  /// **'Build a team to get us ready for an audit'**
  String get embassyDungeonMasterBuildATeamToGetUsReadyForAnAudit;

  /// No description provided for @embassyDungeonMasterThisNodeHasNoModel.
  ///
  /// In en, this message translates to:
  /// **'This node has no model'**
  String get embassyDungeonMasterThisNodeHasNoModel;

  /// No description provided for @embassyDungeonMasterIntro.
  ///
  /// In en, this message translates to:
  /// **'Prepare a team and a plan for the reports, agreements and approvals you run with your partners.'**
  String get embassyDungeonMasterIntro;

  /// No description provided for @embassyDungeonMasterYouDecide.
  ///
  /// In en, this message translates to:
  /// **'You decide.'**
  String get embassyDungeonMasterYouDecide;

  /// No description provided for @embassyDungeonMasterWaiting.
  ///
  /// In en, this message translates to:
  /// **'The node\'s own model is answering. This can take over a minute.'**
  String get embassyDungeonMasterWaiting;

  /// No description provided for @embassyInboundDetailRemoveFromLore.
  ///
  /// In en, this message translates to:
  /// **'Remove from Lore'**
  String get embassyInboundDetailRemoveFromLore;

  /// No description provided for @embassyInboundDetailAddToLore.
  ///
  /// In en, this message translates to:
  /// **'Add to Lore'**
  String get embassyInboundDetailAddToLore;

  /// No description provided for @embassyLoginVaultLocked.
  ///
  /// In en, this message translates to:
  /// **'The node restarted with its vault locked. Open it with the vault passphrase before signing in.'**
  String get embassyLoginVaultLocked;

  /// No description provided for @embassyLoginVaultPassphrase.
  ///
  /// In en, this message translates to:
  /// **'Vault passphrase'**
  String get embassyLoginVaultPassphrase;

  /// No description provided for @embassyLoginUnlockVault.
  ///
  /// In en, this message translates to:
  /// **'Unlock vault'**
  String get embassyLoginUnlockVault;

  /// No description provided for @embassyLoreSearchChunksOfIndexedReports.
  ///
  /// In en, this message translates to:
  /// **'Search chunks of indexed reports'**
  String get embassyLoreSearchChunksOfIndexedReports;

  /// No description provided for @embassyLoreClearSearch.
  ///
  /// In en, this message translates to:
  /// **'Clear search'**
  String get embassyLoreClearSearch;

  /// No description provided for @embassyLoreIndexed.
  ///
  /// In en, this message translates to:
  /// **'Indexed'**
  String get embassyLoreIndexed;

  /// No description provided for @embassyLoreNotIndexed.
  ///
  /// In en, this message translates to:
  /// **'Not indexed'**
  String get embassyLoreNotIndexed;

  /// No description provided for @embassyLoreNoReportsInTheIndex.
  ///
  /// In en, this message translates to:
  /// **'No reports in the index.'**
  String get embassyLoreNoReportsInTheIndex;

  /// No description provided for @embassyLoreNoVerifiedReportsLeftToIndex.
  ///
  /// In en, this message translates to:
  /// **'No verified reports left to index.'**
  String get embassyLoreNoVerifiedReportsLeftToIndex;

  /// No description provided for @embassyLoreIndexAReportFromTheNotIndexedTab.
  ///
  /// In en, this message translates to:
  /// **'Index a report from the \"Not indexed\" tab.'**
  String get embassyLoreIndexAReportFromTheNotIndexedTab;

  /// No description provided for @embassyLoreSearchSummary.
  ///
  /// In en, this message translates to:
  /// **'{chunks, plural, =1{1 chunk} other{{chunks} chunks}} · {reportCount, plural, =1{1 report} other{{reportCount} reports}}'**
  String embassyLoreSearchSummary(num chunks, num reportCount);

  /// No description provided for @embassyRemoteJobLinkRuleAuto.
  ///
  /// In en, this message translates to:
  /// **'Link rule (auto)'**
  String get embassyRemoteJobLinkRuleAuto;

  /// No description provided for @embassyRemoteJobSent.
  ///
  /// In en, this message translates to:
  /// **'Sent'**
  String get embassyRemoteJobSent;

  /// No description provided for @embassyRemoteJobAwaitingPeerApproval.
  ///
  /// In en, this message translates to:
  /// **'Awaiting peer approval'**
  String get embassyRemoteJobAwaitingPeerApproval;

  /// No description provided for @embassyRemoteJobEnded.
  ///
  /// In en, this message translates to:
  /// **'Ended'**
  String get embassyRemoteJobEnded;

  /// No description provided for @embassyRemoteJobPayload.
  ///
  /// In en, this message translates to:
  /// **'Payload'**
  String get embassyRemoteJobPayload;

  /// No description provided for @embassyRemoteJobBytesBytes.
  ///
  /// In en, this message translates to:
  /// **'{bytes, plural, =1{1 byte} other{{bytes} bytes}}'**
  String embassyRemoteJobBytesBytes(num bytes);

  /// No description provided for @embassyRemoteJobDataDeleted.
  ///
  /// In en, this message translates to:
  /// **'Data deleted'**
  String get embassyRemoteJobDataDeleted;

  /// No description provided for @embassyRunsRemoveAssignment.
  ///
  /// In en, this message translates to:
  /// **'Remove assignment'**
  String get embassyRunsRemoveAssignment;

  /// No description provided for @embassyRunsDisableWarning.
  ///
  /// In en, this message translates to:
  /// **'It will not run again. Its history and audit entries stay.'**
  String get embassyRunsDisableWarning;

  /// No description provided for @embassyRunsRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get embassyRunsRemove;

  /// No description provided for @embassyRunsNoAssignmentsYet.
  ///
  /// In en, this message translates to:
  /// **'No assignments yet'**
  String get embassyRunsNoAssignmentsYet;

  /// No description provided for @embassyRunsAssignmentHelp.
  ///
  /// In en, this message translates to:
  /// **'An assignment is an agent that produces an agreement’s report on time. Start by choosing an active agreement.'**
  String get embassyRunsAssignmentHelp;

  /// No description provided for @embassyRunsShowAllHistory.
  ///
  /// In en, this message translates to:
  /// **'Show all history'**
  String get embassyRunsShowAllHistory;

  /// No description provided for @embassyRunsRemoteJobsSentToPeerNodesTools.
  ///
  /// In en, this message translates to:
  /// **'Remote jobs sent to peer nodes’ tools.'**
  String get embassyRunsRemoteJobsSentToPeerNodesTools;

  /// No description provided for @embassyRunsSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Assignments that produce reports for your partners, and their runs.'**
  String get embassyRunsSubtitle;

  /// No description provided for @embassyRunsNewAssignmentFromAgreement.
  ///
  /// In en, this message translates to:
  /// **'New assignment from agreement'**
  String get embassyRunsNewAssignmentFromAgreement;

  /// No description provided for @embassyRunsAssignments.
  ///
  /// In en, this message translates to:
  /// **'Assignments'**
  String get embassyRunsAssignments;

  /// No description provided for @embassyRunsHistory.
  ///
  /// In en, this message translates to:
  /// **'History'**
  String get embassyRunsHistory;

  /// No description provided for @embassyRunDetailReportPath.
  ///
  /// In en, this message translates to:
  /// **'Report path'**
  String get embassyRunDetailReportPath;

  /// No description provided for @embassyRunDetailDryRunReport.
  ///
  /// In en, this message translates to:
  /// **'Dry-run report'**
  String get embassyRunDetailDryRunReport;

  /// No description provided for @embassyRunDetailRepaired.
  ///
  /// In en, this message translates to:
  /// **'The model corrected its first answer once; the report passes the rules.'**
  String get embassyRunDetailRepaired;

  /// No description provided for @embassyRunDetailOnlyAnOfficerCanSeeTheReportContent.
  ///
  /// In en, this message translates to:
  /// **'Only an Officer can see the report content.'**
  String get embassyRunDetailOnlyAnOfficerCanSeeTheReportContent;

  /// No description provided for @embassyRunDetailReportID.
  ///
  /// In en, this message translates to:
  /// **'Report ID'**
  String get embassyRunDetailReportID;

  /// No description provided for @embassyRunDetailAssignment.
  ///
  /// In en, this message translates to:
  /// **'Assignment'**
  String get embassyRunDetailAssignment;

  /// No description provided for @embassyTerminalRetryDelivery.
  ///
  /// In en, this message translates to:
  /// **'Retry delivery'**
  String get embassyTerminalRetryDelivery;

  /// No description provided for @embassyTerminalRunAssignment.
  ///
  /// In en, this message translates to:
  /// **'Run assignment'**
  String get embassyTerminalRunAssignment;

  /// No description provided for @embassyTerminalNoFailedDeliveriesToRetry.
  ///
  /// In en, this message translates to:
  /// **'No failed deliveries to retry.'**
  String get embassyTerminalNoFailedDeliveriesToRetry;

  /// No description provided for @embassyTerminalNoActiveAssignmentsToRun.
  ///
  /// In en, this message translates to:
  /// **'No active assignments to run.'**
  String get embassyTerminalNoActiveAssignmentsToRun;

  /// No description provided for @embassyTerminalVerifyAuditChain.
  ///
  /// In en, this message translates to:
  /// **'Verify audit chain'**
  String get embassyTerminalVerifyAuditChain;

  /// No description provided for @embassyTerminalSummary.
  ///
  /// In en, this message translates to:
  /// **'{nodeCount, plural, =1{1 node} other{{nodeCount} nodes}} · {edgeCount, plural, =1{1 link} other{{edgeCount} links}} · Actions apply to the selected node.'**
  String embassyTerminalSummary(num nodeCount, num edgeCount);

  /// No description provided for @embassyTerminalNodesSummary.
  ///
  /// In en, this message translates to:
  /// **'{nodeCount, plural, =1{1 node} other{{nodeCount} nodes}} · Actions apply to the selected node only.'**
  String embassyTerminalNodesSummary(num nodeCount);

  /// No description provided for @embassyTerminalMultiNodeMap.
  ///
  /// In en, this message translates to:
  /// **'Multi-node map'**
  String get embassyTerminalMultiNodeMap;

  /// No description provided for @embassyTerminalAutoLayout.
  ///
  /// In en, this message translates to:
  /// **'Auto-layout'**
  String get embassyTerminalAutoLayout;

  /// No description provided for @embassyTerminalAddNode.
  ///
  /// In en, this message translates to:
  /// **'Add node'**
  String get embassyTerminalAddNode;

  /// No description provided for @embassyTerminalMap.
  ///
  /// In en, this message translates to:
  /// **'Map'**
  String get embassyTerminalMap;

  /// No description provided for @embassyTerminalNodes.
  ///
  /// In en, this message translates to:
  /// **'Nodes'**
  String get embassyTerminalNodes;

  /// No description provided for @embassyTerminalInspector.
  ///
  /// In en, this message translates to:
  /// **'Inspector'**
  String get embassyTerminalInspector;

  /// No description provided for @embassyTerminalShowNodeList.
  ///
  /// In en, this message translates to:
  /// **'Show node list'**
  String get embassyTerminalShowNodeList;

  /// No description provided for @embassyTerminalShowInspector.
  ///
  /// In en, this message translates to:
  /// **'Show inspector'**
  String get embassyTerminalShowInspector;

  /// No description provided for @embassyToolsLinks.
  ///
  /// In en, this message translates to:
  /// **'Links'**
  String get embassyToolsLinks;

  /// No description provided for @embassyToolsTheCatalogueIsReadOnlyAnOperatorMakesChanges.
  ///
  /// In en, this message translates to:
  /// **'The catalogue is read-only; an Operator makes changes.'**
  String get embassyToolsTheCatalogueIsReadOnlyAnOperatorMakesChanges;

  /// No description provided for @embassyAuditListPeerStatusChanged.
  ///
  /// In en, this message translates to:
  /// **'Peer status changed'**
  String get embassyAuditListPeerStatusChanged;

  /// No description provided for @embassyAuditListToolLinkChanged.
  ///
  /// In en, this message translates to:
  /// **'Tool link changed'**
  String get embassyAuditListToolLinkChanged;

  /// No description provided for @embassyChatNoChanges.
  ///
  /// In en, this message translates to:
  /// **'No changes made. Specify the action and target or choose from All actions.'**
  String get embassyChatNoChanges;

  /// No description provided for @embassyChatResultsBelow.
  ///
  /// In en, this message translates to:
  /// **'Results below.'**
  String get embassyChatResultsBelow;

  /// No description provided for @embassyChatReviewTheProposedActions.
  ///
  /// In en, this message translates to:
  /// **'Review the proposed actions.'**
  String get embassyChatReviewTheProposedActions;

  /// No description provided for @embassyChatStoppedRemainingStepsWereNotStarted.
  ///
  /// In en, this message translates to:
  /// **'Stopped. Remaining steps were not started.'**
  String get embassyChatStoppedRemainingStepsWereNotStarted;

  /// No description provided for @embassyChatAllActions.
  ///
  /// In en, this message translates to:
  /// **'All actions'**
  String get embassyChatAllActions;

  /// No description provided for @embassyChatAddStep.
  ///
  /// In en, this message translates to:
  /// **'Add step'**
  String get embassyChatAddStep;

  /// No description provided for @embassyChatDungeonMasterIsTyping.
  ///
  /// In en, this message translates to:
  /// **'Dungeon Master is typing'**
  String get embassyChatDungeonMasterIsTyping;

  /// No description provided for @embassyChatWhatWouldYouLikeToDoOnThisNode.
  ///
  /// In en, this message translates to:
  /// **'What would you like to do on this node?'**
  String get embassyChatWhatWouldYouLikeToDoOnThisNode;

  /// No description provided for @embassyChatShowNodeHealth.
  ///
  /// In en, this message translates to:
  /// **'Show node health'**
  String get embassyChatShowNodeHealth;

  /// No description provided for @embassyChatListPendingJobs.
  ///
  /// In en, this message translates to:
  /// **'List pending jobs'**
  String get embassyChatListPendingJobs;

  /// No description provided for @embassyChatShowReportsAwaitingApproval.
  ///
  /// In en, this message translates to:
  /// **'Show reports awaiting approval'**
  String get embassyChatShowReportsAwaitingApproval;

  /// No description provided for @embassyChatSummarizeRecentAuditEntries.
  ///
  /// In en, this message translates to:
  /// **'Summarize recent audit entries'**
  String get embassyChatSummarizeRecentAuditEntries;

  /// No description provided for @embassyChatNeverSharePasswordsKeysOrSignatures.
  ///
  /// In en, this message translates to:
  /// **'Never share passwords, keys or signatures.'**
  String get embassyChatNeverSharePasswordsKeysOrSignatures;

  /// No description provided for @embassyChatAwaitingYourApproval.
  ///
  /// In en, this message translates to:
  /// **'Awaiting your approval'**
  String get embassyChatAwaitingYourApproval;

  /// No description provided for @embassyChatRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get embassyChatRemove;

  /// No description provided for @embassyChatConfirmAndApply.
  ///
  /// In en, this message translates to:
  /// **'Confirm and apply'**
  String get embassyChatConfirmAndApply;

  /// No description provided for @embassyChatProposalCancelled.
  ///
  /// In en, this message translates to:
  /// **'Proposal cancelled.'**
  String get embassyChatProposalCancelled;

  /// No description provided for @embassyChatActionsAwaitingConfirmation.
  ///
  /// In en, this message translates to:
  /// **'Awaiting confirmation'**
  String get embassyChatActionsAwaitingConfirmation;

  /// No description provided for @embassyChatActionsSendDirectlyToNode.
  ///
  /// In en, this message translates to:
  /// **'Send directly to node'**
  String get embassyChatActionsSendDirectlyToNode;

  /// No description provided for @embassyChatEditorChooseAnAction.
  ///
  /// In en, this message translates to:
  /// **'Choose an action'**
  String get embassyChatEditorChooseAnAction;

  /// No description provided for @embassyChatEditorRequiresReview.
  ///
  /// In en, this message translates to:
  /// **'Requires review'**
  String get embassyChatEditorRequiresReview;

  /// No description provided for @embassyChatEditorQueries.
  ///
  /// In en, this message translates to:
  /// **'Queries'**
  String get embassyChatEditorQueries;

  /// No description provided for @embassyChatEditorInteger.
  ///
  /// In en, this message translates to:
  /// **'Integer'**
  String get embassyChatEditorInteger;

  /// No description provided for @embassyChatEditorCommaSeparated.
  ///
  /// In en, this message translates to:
  /// **'Comma separated'**
  String get embassyChatEditorCommaSeparated;

  /// No description provided for @embassyChatEditorRequiredHint.
  ///
  /// In en, this message translates to:
  /// **'Starred fields are required. Do not enter secrets.'**
  String get embassyChatEditorRequiredHint;

  /// No description provided for @embassyChatEditorCheckThisValue.
  ///
  /// In en, this message translates to:
  /// **'Check this value'**
  String get embassyChatEditorCheckThisValue;

  /// No description provided for @embassyChatEditorReview.
  ///
  /// In en, this message translates to:
  /// **'Review'**
  String get embassyChatEditorReview;

  /// No description provided for @embassyChatEditorQuery.
  ///
  /// In en, this message translates to:
  /// **'Query'**
  String get embassyChatEditorQuery;

  /// No description provided for @embassyChatResultCountItems.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 item} other{{count} items}}'**
  String embassyChatResultCountItems(num count);

  /// No description provided for @embassyChatResultAndNMore.
  ///
  /// In en, this message translates to:
  /// **'and {n} more'**
  String embassyChatResultAndNMore(Object n);

  /// No description provided for @embassyChatResultNothingFound.
  ///
  /// In en, this message translates to:
  /// **'Nothing found.'**
  String get embassyChatResultNothingFound;

  /// No description provided for @embassyDeliveryPathIssue.
  ///
  /// In en, this message translates to:
  /// **'Issue'**
  String get embassyDeliveryPathIssue;

  /// No description provided for @embassyDeliveryPathToPeer.
  ///
  /// In en, this message translates to:
  /// **'To {peer}'**
  String embassyDeliveryPathToPeer(Object peer);

  /// No description provided for @embassyDeliveryPathMessageQueued.
  ///
  /// In en, this message translates to:
  /// **'Message queued'**
  String get embassyDeliveryPathMessageQueued;

  /// No description provided for @embassyDeliveryPathReportPrepared.
  ///
  /// In en, this message translates to:
  /// **'Report prepared'**
  String get embassyDeliveryPathReportPrepared;

  /// No description provided for @embassyDeliveryPathHashWrittenOnChain.
  ///
  /// In en, this message translates to:
  /// **'Hash written on chain'**
  String get embassyDeliveryPathHashWrittenOnChain;

  /// No description provided for @embassyDeliveryPathReceivedByThePeerNode.
  ///
  /// In en, this message translates to:
  /// **'Received by the peer node'**
  String get embassyDeliveryPathReceivedByThePeerNode;

  /// No description provided for @embassyDeliveryNoRetry.
  ///
  /// In en, this message translates to:
  /// **'{attempts} attempts made. It will not retry on its own.'**
  String embassyDeliveryNoRetry(String attempts);

  /// No description provided for @embassyDeliveryAttemptCount.
  ///
  /// In en, this message translates to:
  /// **'{attempts} attempts'**
  String embassyDeliveryAttemptCount(String attempts);

  /// No description provided for @embassyDeliveryPathAttempts.
  ///
  /// In en, this message translates to:
  /// **'Attempts'**
  String get embassyDeliveryPathAttempts;

  /// No description provided for @embassyDeliveryPathLastActivity.
  ///
  /// In en, this message translates to:
  /// **'Last activity'**
  String get embassyDeliveryPathLastActivity;

  /// No description provided for @embassyDeliveryPathEnvelopeID.
  ///
  /// In en, this message translates to:
  /// **'Envelope ID'**
  String get embassyDeliveryPathEnvelopeID;

  /// No description provided for @embassyDeliveryPathHashRecord.
  ///
  /// In en, this message translates to:
  /// **'Hash record'**
  String get embassyDeliveryPathHashRecord;

  /// No description provided for @embassyDeliveryPathHashComparedWithTheChain.
  ///
  /// In en, this message translates to:
  /// **'Hash compared with the chain'**
  String get embassyDeliveryPathHashComparedWithTheChain;

  /// No description provided for @embassyDeliveryPathSchemaChecked.
  ///
  /// In en, this message translates to:
  /// **'Schema checked'**
  String get embassyDeliveryPathSchemaChecked;

  /// No description provided for @embassyDeliveryPathReceiptWrittenOnChain.
  ///
  /// In en, this message translates to:
  /// **'Receipt written on chain'**
  String get embassyDeliveryPathReceiptWrittenOnChain;

  /// No description provided for @embassyDeliveryPathAwaitingADecision.
  ///
  /// In en, this message translates to:
  /// **'Awaiting a decision'**
  String get embassyDeliveryPathAwaitingADecision;

  /// No description provided for @embassyDeliveryPathAnOfficerCanDisputeIt.
  ///
  /// In en, this message translates to:
  /// **'An Officer can dispute it'**
  String get embassyDeliveryPathAnOfficerCanDisputeIt;

  /// No description provided for @embassyDeliveryPathWrongType.
  ///
  /// In en, this message translates to:
  /// **'Wrong type'**
  String get embassyDeliveryPathWrongType;

  /// No description provided for @embassyDeliveryPathRequiredFieldMissing.
  ///
  /// In en, this message translates to:
  /// **'Required field missing'**
  String get embassyDeliveryPathRequiredFieldMissing;

  /// No description provided for @embassyDeliveryPathNotAnAllowedValue.
  ///
  /// In en, this message translates to:
  /// **'Not an allowed value'**
  String get embassyDeliveryPathNotAnAllowedValue;

  /// No description provided for @embassyDeliveryMessageAgreementTerms.
  ///
  /// In en, this message translates to:
  /// **'Agreement proposal'**
  String get embassyDeliveryMessageAgreementTerms;

  /// No description provided for @embassyDeliveryMessageChangeRequest.
  ///
  /// In en, this message translates to:
  /// **'Change request'**
  String get embassyDeliveryMessageChangeRequest;

  /// No description provided for @embassyDeliveryMessageTermsMismatch.
  ///
  /// In en, this message translates to:
  /// **'Terms mismatch'**
  String get embassyDeliveryMessageTermsMismatch;

  /// No description provided for @embassyDeliveryMessagePairRequest.
  ///
  /// In en, this message translates to:
  /// **'Pairing request'**
  String get embassyDeliveryMessagePairRequest;

  /// No description provided for @embassyDeliveryMessagePairAccept.
  ///
  /// In en, this message translates to:
  /// **'Pairing accepted'**
  String get embassyDeliveryMessagePairAccept;

  /// No description provided for @embassyDeliveryMessagePairReject.
  ///
  /// In en, this message translates to:
  /// **'Pairing rejected'**
  String get embassyDeliveryMessagePairReject;

  /// No description provided for @embassyDeliveryMessagePairRevoke.
  ///
  /// In en, this message translates to:
  /// **'Pairing revoked'**
  String get embassyDeliveryMessagePairRevoke;

  /// No description provided for @embassyDeliveryDownloaded.
  ///
  /// In en, this message translates to:
  /// **'Downloaded {filename}.'**
  String embassyDeliveryDownloaded(String filename);

  /// No description provided for @embassyDeliveryPeerMessageNumber.
  ///
  /// In en, this message translates to:
  /// **'Peer message #{number}'**
  String embassyDeliveryPeerMessageNumber(Object number);

  /// No description provided for @embassyDeliveryReportShort.
  ///
  /// In en, this message translates to:
  /// **'Report {short}'**
  String embassyDeliveryReportShort(Object short);

  /// No description provided for @embassyFeedbackCopyDetails.
  ///
  /// In en, this message translates to:
  /// **'Copy details'**
  String get embassyFeedbackCopyDetails;

  /// No description provided for @embassyFeedbackYourWalletIsOnMonadTestnet.
  ///
  /// In en, this message translates to:
  /// **'Your wallet is on Monad Testnet.'**
  String get embassyFeedbackYourWalletIsOnMonadTestnet;

  /// No description provided for @embassyFeedbackSwitchNetworkFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not switch to Monad Testnet. Open your wallet and approve the request.'**
  String get embassyFeedbackSwitchNetworkFailed;

  /// No description provided for @embassyIdentityListHideLabel.
  ///
  /// In en, this message translates to:
  /// **'Hide {label}'**
  String embassyIdentityListHideLabel(Object label);

  /// No description provided for @embassyIdentityListShowLabel.
  ///
  /// In en, this message translates to:
  /// **'Show {label}'**
  String embassyIdentityListShowLabel(Object label);

  /// No description provided for @embassyJobsBoardCountViolations.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 violation} other{{count} violations}}'**
  String embassyJobsBoardCountViolations(num count);

  /// No description provided for @embassyJobsBoardAutoByLink.
  ///
  /// In en, this message translates to:
  /// **'Auto by link'**
  String get embassyJobsBoardAutoByLink;

  /// No description provided for @embassyJobsBoardDataDeleted.
  ///
  /// In en, this message translates to:
  /// **'data deleted'**
  String get embassyJobsBoardDataDeleted;

  /// No description provided for @embassyJobsBoardKind.
  ///
  /// In en, this message translates to:
  /// **'Kind'**
  String get embassyJobsBoardKind;

  /// No description provided for @embassyJobsBoardRunning.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get embassyJobsBoardRunning;

  /// No description provided for @embassyJobsBoardAwaitingApproval.
  ///
  /// In en, this message translates to:
  /// **'Awaiting approval'**
  String get embassyJobsBoardAwaitingApproval;

  /// No description provided for @embassyJobsBoardDone.
  ///
  /// In en, this message translates to:
  /// **'Done'**
  String get embassyJobsBoardDone;

  /// No description provided for @embassyJobsBoardRecordTotal.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 record} other{{count} records}}'**
  String embassyJobsBoardRecordTotal(num count);

  /// No description provided for @embassyJobsBoardNoJobsYet.
  ///
  /// In en, this message translates to:
  /// **'No jobs yet.'**
  String get embassyJobsBoardNoJobsYet;

  /// No description provided for @embassyJobsBoardAnAssignmentShowsUpHereWhenItRuns.
  ///
  /// In en, this message translates to:
  /// **'An assignment shows up here when it runs.'**
  String get embassyJobsBoardAnAssignmentShowsUpHereWhenItRuns;

  /// No description provided for @embassyJobsBoardUseSendRemoteJobToCallAPeerSTool.
  ///
  /// In en, this message translates to:
  /// **'Use “Send remote job” to call a peer’s tool.'**
  String get embassyJobsBoardUseSendRemoteJobToCallAPeerSTool;

  /// No description provided for @embassyJobsBoardJob.
  ///
  /// In en, this message translates to:
  /// **'Job'**
  String get embassyJobsBoardJob;

  /// No description provided for @embassyJobsBoardPartner.
  ///
  /// In en, this message translates to:
  /// **'Partner'**
  String get embassyJobsBoardPartner;

  /// No description provided for @embassyLinkTermsExpires.
  ///
  /// In en, this message translates to:
  /// **'Expires'**
  String get embassyLinkTermsExpires;

  /// No description provided for @embassyLinkTermsQuotaAndExpiry.
  ///
  /// In en, this message translates to:
  /// **'Quota and expiry'**
  String get embassyLinkTermsQuotaAndExpiry;

  /// No description provided for @embassyLinkTermsMaximumAcceptedJobsInARollingHour.
  ///
  /// In en, this message translates to:
  /// **'Maximum accepted jobs in a rolling hour'**
  String get embassyLinkTermsMaximumAcceptedJobsInARollingHour;

  /// No description provided for @embassyLinkTermsChooseExpiryDateAndTime.
  ///
  /// In en, this message translates to:
  /// **'Choose expiry date and time'**
  String get embassyLinkTermsChooseExpiryDateAndTime;

  /// No description provided for @embassyLinkTermsEnterAPositiveQuotaAndAFutureDate.
  ///
  /// In en, this message translates to:
  /// **'Enter a positive quota and a future date.'**
  String get embassyLinkTermsEnterAPositiveQuotaAndAFutureDate;

  /// No description provided for @embassyLoreChunkChunkNo.
  ///
  /// In en, this message translates to:
  /// **'Chunk #{chunkNo}'**
  String embassyLoreChunkChunkNo(Object chunkNo);

  /// No description provided for @embassyLoreShowReport.
  ///
  /// In en, this message translates to:
  /// **'Show report'**
  String get embassyLoreShowReport;

  /// No description provided for @embassyLoreSender.
  ///
  /// In en, this message translates to:
  /// **'Sender'**
  String get embassyLoreSender;

  /// No description provided for @embassyLoreOpenInDelivery.
  ///
  /// In en, this message translates to:
  /// **'Open in Delivery'**
  String get embassyLoreOpenInDelivery;

  /// No description provided for @embassyOfficersPanelOfficers.
  ///
  /// In en, this message translates to:
  /// **'Officers'**
  String get embassyOfficersPanelOfficers;

  /// No description provided for @embassyPartnerDialogsThisNodeIsUnavailableForPairing.
  ///
  /// In en, this message translates to:
  /// **'This node is unavailable for pairing.'**
  String get embassyPartnerDialogsThisNodeIsUnavailableForPairing;

  /// No description provided for @embassyPartnerKeyUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Directory key unavailable. Verify the wallet address with the peer.'**
  String get embassyPartnerKeyUnavailable;

  /// No description provided for @embassyPartnerDialogsEncryptionKeyFromTheMonadDirectory.
  ///
  /// In en, this message translates to:
  /// **'Encryption key from the Monad directory'**
  String get embassyPartnerDialogsEncryptionKeyFromTheMonadDirectory;

  /// No description provided for @embassyPartnerVerifiedKey.
  ///
  /// In en, this message translates to:
  /// **'I verified the key fingerprint with the peer over a separate channel.'**
  String get embassyPartnerVerifiedKey;

  /// No description provided for @embassyPartnerEndpointHint.
  ///
  /// In en, this message translates to:
  /// **'The peer\'s federation endpoint; ask the peer for it.'**
  String get embassyPartnerEndpointHint;

  /// No description provided for @embassyPartnerVersionsHint.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 version} other{{count} versions}} · Select a version to inspect and compare.'**
  String embassyPartnerVersionsHint(num count);

  /// No description provided for @embassyPartnerLatest.
  ///
  /// In en, this message translates to:
  /// **'Latest'**
  String get embassyPartnerLatest;

  /// No description provided for @embassyPartnerVersions.
  ///
  /// In en, this message translates to:
  /// **'Versions'**
  String get embassyPartnerVersions;

  /// No description provided for @embassyPartnerOlderVersion.
  ///
  /// In en, this message translates to:
  /// **'Older version'**
  String get embassyPartnerOlderVersion;

  /// No description provided for @embassyPartnerCompareWith.
  ///
  /// In en, this message translates to:
  /// **'Compare with'**
  String get embassyPartnerCompareWith;

  /// No description provided for @embassyPartnerNoComparisonThisVersionOnly.
  ///
  /// In en, this message translates to:
  /// **'No comparison (this version only)'**
  String get embassyPartnerNoComparisonThisVersionOnly;

  /// No description provided for @embassyPartnerLatestDetail.
  ///
  /// In en, this message translates to:
  /// **' (Latest)'**
  String get embassyPartnerLatestDetail;

  /// No description provided for @embassyPartnerFIELD.
  ///
  /// In en, this message translates to:
  /// **'FIELD'**
  String get embassyPartnerFIELD;

  /// No description provided for @embassyPartnerSelected.
  ///
  /// In en, this message translates to:
  /// **'(Selected)'**
  String get embassyPartnerSelected;

  /// No description provided for @embassyPartnerCompare.
  ///
  /// In en, this message translates to:
  /// **'(Compare)'**
  String get embassyPartnerCompare;

  /// No description provided for @embassyPartnerCreated.
  ///
  /// In en, this message translates to:
  /// **'Created'**
  String get embassyPartnerCreated;

  /// No description provided for @embassyPartnerFIELDCHANGES.
  ///
  /// In en, this message translates to:
  /// **'FIELD CHANGES'**
  String get embassyPartnerFIELDCHANGES;

  /// No description provided for @embassyPartnerNoFieldOrColumnDifferences.
  ///
  /// In en, this message translates to:
  /// **'No field or column differences.'**
  String get embassyPartnerNoFieldOrColumnDifferences;

  /// No description provided for @embassyPartnerValidateExampleAndPreviewHash.
  ///
  /// In en, this message translates to:
  /// **'Validate example and preview hash'**
  String get embassyPartnerValidateExampleAndPreviewHash;

  /// No description provided for @embassyReportTableShowMoreRowsShownTotal.
  ///
  /// In en, this message translates to:
  /// **'Show more rows ({shown}/{total})'**
  String embassyReportTableShowMoreRowsShownTotal(Object shown, Object total);

  /// No description provided for @embassyRunnerManual.
  ///
  /// In en, this message translates to:
  /// **'Manual'**
  String get embassyRunnerManual;

  /// No description provided for @embassyRunnerPassed.
  ///
  /// In en, this message translates to:
  /// **'Passed'**
  String get embassyRunnerPassed;

  /// No description provided for @embassyRunnerDidNotPass.
  ///
  /// In en, this message translates to:
  /// **'Did not pass'**
  String get embassyRunnerDidNotPass;

  /// No description provided for @embassyRunnerDryRunFailed.
  ///
  /// In en, this message translates to:
  /// **'Dry run failed'**
  String get embassyRunnerDryRunFailed;

  /// No description provided for @embassyRunnerDryRunNeeded.
  ///
  /// In en, this message translates to:
  /// **'Dry run needed'**
  String get embassyRunnerDryRunNeeded;

  /// No description provided for @embassyRunnerDryRunInProgress.
  ///
  /// In en, this message translates to:
  /// **'Dry run in progress'**
  String get embassyRunnerDryRunInProgress;

  /// No description provided for @embassyRunnerReady.
  ///
  /// In en, this message translates to:
  /// **'Ready'**
  String get embassyRunnerReady;

  /// No description provided for @embassyRunnerOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get embassyRunnerOff;

  /// No description provided for @embassyRunnerCountAssignments.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 assignment} other{{count} assignments}}'**
  String embassyRunnerCountAssignments(num count);

  /// No description provided for @embassyRunnerLastRun.
  ///
  /// In en, this message translates to:
  /// **'Last run'**
  String get embassyRunnerLastRun;

  /// No description provided for @embassyRunnerLast.
  ///
  /// In en, this message translates to:
  /// **'Last:'**
  String get embassyRunnerLast;

  /// No description provided for @embassyRunnerTheLastDryRunSPageSaysWhy.
  ///
  /// In en, this message translates to:
  /// **'The last dry run’s page says why.'**
  String get embassyRunnerTheLastDryRunSPageSaysWhy;

  /// No description provided for @embassyRunnerDryRunHelp.
  ///
  /// In en, this message translates to:
  /// **'A dry run has to pass first. Its report is not sent to anyone.'**
  String get embassyRunnerDryRunHelp;

  /// No description provided for @embassyRunnerTheAssignmentCanRunOnceItPasses.
  ///
  /// In en, this message translates to:
  /// **'The assignment can run once it passes.'**
  String get embassyRunnerTheAssignmentCanRunOnceItPasses;

  /// No description provided for @embassyRunnerTheReportGoesToTheOfficerWhenItEnds.
  ///
  /// In en, this message translates to:
  /// **'The report goes to the Officer when it ends.'**
  String get embassyRunnerTheReportGoesToTheOfficerWhenItEnds;

  /// No description provided for @embassyRunnerARunSendsItsReportToTheOfficerForApproval.
  ///
  /// In en, this message translates to:
  /// **'A run sends its report to the Officer for approval.'**
  String get embassyRunnerARunSendsItsReportToTheOfficerForApproval;

  /// No description provided for @embassyRunnerTurnedOffOnThePlatformTurnItOnThere.
  ///
  /// In en, this message translates to:
  /// **'Turned off on the platform; turn it on there.'**
  String get embassyRunnerTurnedOffOnThePlatformTurnItOnThere;

  /// No description provided for @embassyRunnerTryAgain.
  ///
  /// In en, this message translates to:
  /// **'Try again'**
  String get embassyRunnerTryAgain;

  /// No description provided for @embassyRunnerStartDryRun.
  ///
  /// In en, this message translates to:
  /// **'Start dry run'**
  String get embassyRunnerStartDryRun;

  /// No description provided for @embassyRunnerWatch.
  ///
  /// In en, this message translates to:
  /// **'Watch'**
  String get embassyRunnerWatch;

  /// No description provided for @embassyRunnerRunDetails.
  ///
  /// In en, this message translates to:
  /// **'Details'**
  String get embassyRunnerRunDetails;

  /// No description provided for @embassyRunnerToolsAllowed.
  ///
  /// In en, this message translates to:
  /// **'Tools allowed'**
  String get embassyRunnerToolsAllowed;

  /// No description provided for @embassyRunnerNoTools.
  ///
  /// In en, this message translates to:
  /// **'No tools'**
  String get embassyRunnerNoTools;

  /// No description provided for @embassyRunnerTurnCount.
  ///
  /// In en, this message translates to:
  /// **'{turns, plural, =1{1 turn} other{{turns} turns}}'**
  String embassyRunnerTurnCount(num turns);

  /// No description provided for @embassyRunnerPromptVersion.
  ///
  /// In en, this message translates to:
  /// **'Prompt version'**
  String get embassyRunnerPromptVersion;

  /// No description provided for @embassyRunnerSource.
  ///
  /// In en, this message translates to:
  /// **'Source'**
  String get embassyRunnerSource;

  /// No description provided for @embassyRunnerBoundOnThisNode.
  ///
  /// In en, this message translates to:
  /// **'Bound on this node'**
  String get embassyRunnerBoundOnThisNode;

  /// No description provided for @embassyRunnerSyncedFromPlatform.
  ///
  /// In en, this message translates to:
  /// **'Synced from platform'**
  String get embassyRunnerSyncedFromPlatform;

  /// No description provided for @embassyRunnerTheAgentSPrompt.
  ///
  /// In en, this message translates to:
  /// **'The agent’s prompt'**
  String get embassyRunnerTheAgentSPrompt;

  /// No description provided for @embassyRunnerNextRun.
  ///
  /// In en, this message translates to:
  /// **'Next run'**
  String get embassyRunnerNextRun;

  /// No description provided for @embassyRunnerLastRuns.
  ///
  /// In en, this message translates to:
  /// **'Last runs'**
  String get embassyRunnerLastRuns;

  /// No description provided for @embassyRunnerItHasNotRunYet.
  ///
  /// In en, this message translates to:
  /// **'It has not run yet.'**
  String get embassyRunnerItHasNotRunYet;

  /// No description provided for @embassyRunnerDryRunAgain.
  ///
  /// In en, this message translates to:
  /// **'Dry run again'**
  String get embassyRunnerDryRunAgain;

  /// No description provided for @embassyRunTheModelDidNotFitInMemoryAndCouldNotLoad.
  ///
  /// In en, this message translates to:
  /// **'The model did not fit in memory and could not load.'**
  String get embassyRunTheModelDidNotFitInMemoryAndCouldNotLoad;

  /// No description provided for @embassyRunNotAllowed.
  ///
  /// In en, this message translates to:
  /// **'Not allowed'**
  String get embassyRunNotAllowed;

  /// No description provided for @embassyRunUnknownTool.
  ///
  /// In en, this message translates to:
  /// **'Unknown tool'**
  String get embassyRunUnknownTool;

  /// No description provided for @embassyRunInvalidArguments.
  ///
  /// In en, this message translates to:
  /// **'Invalid arguments'**
  String get embassyRunInvalidArguments;

  /// No description provided for @embassyRunTimedOut.
  ///
  /// In en, this message translates to:
  /// **'Timed out'**
  String get embassyRunTimedOut;

  /// No description provided for @embassyRunAddressBlocked.
  ///
  /// In en, this message translates to:
  /// **'Address blocked'**
  String get embassyRunAddressBlocked;

  /// No description provided for @embassyRunToolDidNotAnswer.
  ///
  /// In en, this message translates to:
  /// **'Tool did not answer'**
  String get embassyRunToolDidNotAnswer;

  /// No description provided for @embassyShellMultiNode.
  ///
  /// In en, this message translates to:
  /// **'Multi-node'**
  String get embassyShellMultiNode;

  /// No description provided for @embassyShellReporting.
  ///
  /// In en, this message translates to:
  /// **'Reporting'**
  String get embassyShellReporting;

  /// No description provided for @embassyShellWorkspace.
  ///
  /// In en, this message translates to:
  /// **'Workspace'**
  String get embassyShellWorkspace;

  /// No description provided for @embassyShellNetworkSecurity.
  ///
  /// In en, this message translates to:
  /// **'Network & security'**
  String get embassyShellNetworkSecurity;

  /// No description provided for @embassyToolLinksCheckToolsQuota.
  ///
  /// In en, this message translates to:
  /// **'Check tools & quota'**
  String get embassyToolLinksCheckToolsQuota;

  /// No description provided for @embassyToolLinksConditionsUnknown.
  ///
  /// In en, this message translates to:
  /// **'Could not verify support for conditions. Only a tool list can be sent.'**
  String get embassyToolLinksConditionsUnknown;

  /// No description provided for @embassyToolLinksWeCall.
  ///
  /// In en, this message translates to:
  /// **'We call'**
  String get embassyToolLinksWeCall;

  /// No description provided for @embassyToolLinksOpenToThem.
  ///
  /// In en, this message translates to:
  /// **'Open to them'**
  String get embassyToolLinksOpenToThem;

  /// No description provided for @embassyToolLinksHelp.
  ///
  /// In en, this message translates to:
  /// **'On-chain tool links with peers: which of our tools they may call and which of theirs we call.'**
  String get embassyToolLinksHelp;

  /// No description provided for @embassyToolLinksPeer.
  ///
  /// In en, this message translates to:
  /// **'Peer'**
  String get embassyToolLinksPeer;

  /// No description provided for @embassyToolLinksDirection.
  ///
  /// In en, this message translates to:
  /// **'Direction'**
  String get embassyToolLinksDirection;

  /// No description provided for @embassyToolEndpoint.
  ///
  /// In en, this message translates to:
  /// **'Endpoint'**
  String get embassyToolEndpoint;

  /// No description provided for @embassyToolAllowed.
  ///
  /// In en, this message translates to:
  /// **'Allowed'**
  String get embassyToolAllowed;

  /// No description provided for @embassyToolBlocked.
  ///
  /// In en, this message translates to:
  /// **'Blocked'**
  String get embassyToolBlocked;

  /// No description provided for @embassyTopologyCanvasActiveAgreementCountAgreements.
  ///
  /// In en, this message translates to:
  /// **'{activeAgreementCount, plural, =1{1 agreement} other{{activeAgreementCount} agreements}}'**
  String embassyTopologyCanvasActiveAgreementCountAgreements(
      num activeAgreementCount);

  /// No description provided for @embassyTopologyCanvasProposalPending.
  ///
  /// In en, this message translates to:
  /// **'Proposal pending'**
  String get embassyTopologyCanvasProposalPending;

  /// No description provided for @embassyTopologyCanvasActiveLinkCountLinks.
  ///
  /// In en, this message translates to:
  /// **'{activeLinkCount, plural, =1{1 link} other{{activeLinkCount} links}}'**
  String embassyTopologyCanvasActiveLinkCountLinks(num activeLinkCount);

  /// No description provided for @embassyTopologyCanvasPending.
  ///
  /// In en, this message translates to:
  /// **'Pending'**
  String get embassyTopologyCanvasPending;

  /// No description provided for @embassyTopologyCanvasIssue.
  ///
  /// In en, this message translates to:
  /// **'Issue'**
  String get embassyTopologyCanvasIssue;

  /// No description provided for @embassyTopologyCanvasManaged.
  ///
  /// In en, this message translates to:
  /// **'Managed'**
  String get embassyTopologyCanvasManaged;

  /// No description provided for @embassyTopologyCanvasPeerNode.
  ///
  /// In en, this message translates to:
  /// **'Peer node'**
  String get embassyTopologyCanvasPeerNode;

  /// No description provided for @embassyTopologyCanvasDirectory.
  ///
  /// In en, this message translates to:
  /// **'Directory'**
  String get embassyTopologyCanvasDirectory;

  /// No description provided for @embassyTopologyCanvasFrozen.
  ///
  /// In en, this message translates to:
  /// **'Frozen'**
  String get embassyTopologyCanvasFrozen;

  /// No description provided for @embassyTopologyCanvasCountRoles.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 role} other{{count} roles}}'**
  String embassyTopologyCanvasCountRoles(num count);

  /// No description provided for @embassyTopologyCanvasEventCountEvents.
  ///
  /// In en, this message translates to:
  /// **'{eventCount, plural, =1{1 event} other{{eventCount} events}}'**
  String embassyTopologyCanvasEventCountEvents(num eventCount);

  /// No description provided for @embassyTopologyCanvasActiveAgreementCountAgr.
  ///
  /// In en, this message translates to:
  /// **'{activeAgreementCount} agr.'**
  String embassyTopologyCanvasActiveAgreementCountAgr(
      Object activeAgreementCount);

  /// No description provided for @embassyTopologyCanvasLinkCountLinks.
  ///
  /// In en, this message translates to:
  /// **'{linkCount, plural, =1{1 link} other{{linkCount} links}}'**
  String embassyTopologyCanvasLinkCountLinks(num linkCount);

  /// No description provided for @embassyTopologyCanvasZoomIn.
  ///
  /// In en, this message translates to:
  /// **'Zoom in'**
  String get embassyTopologyCanvasZoomIn;

  /// No description provided for @embassyTopologyCanvasZoomOut.
  ///
  /// In en, this message translates to:
  /// **'Zoom out'**
  String get embassyTopologyCanvasZoomOut;

  /// No description provided for @embassyTopologyCanvasFitToView.
  ///
  /// In en, this message translates to:
  /// **'Fit to view'**
  String get embassyTopologyCanvasFitToView;

  /// No description provided for @embassyTopologyPanelsHideNodeList.
  ///
  /// In en, this message translates to:
  /// **'Hide node list'**
  String get embassyTopologyPanelsHideNodeList;

  /// No description provided for @embassyTopologyPanelsSearchNodes.
  ///
  /// In en, this message translates to:
  /// **'Search nodes'**
  String get embassyTopologyPanelsSearchNodes;

  /// No description provided for @embassyTopologyPanelsManagedNodes.
  ///
  /// In en, this message translates to:
  /// **'Managed nodes'**
  String get embassyTopologyPanelsManagedNodes;

  /// No description provided for @embassyTopologyPanelsPeerNodes.
  ///
  /// In en, this message translates to:
  /// **'Peer nodes'**
  String get embassyTopologyPanelsPeerNodes;

  /// No description provided for @embassyTopologyPanelsConnectionInspector.
  ///
  /// In en, this message translates to:
  /// **'Connection inspector'**
  String get embassyTopologyPanelsConnectionInspector;

  /// No description provided for @embassyTopologyPanelsNodeInspector.
  ///
  /// In en, this message translates to:
  /// **'Node inspector'**
  String get embassyTopologyPanelsNodeInspector;

  /// No description provided for @embassyTopologyPanelsHideInspector.
  ///
  /// In en, this message translates to:
  /// **'Hide inspector'**
  String get embassyTopologyPanelsHideInspector;

  /// No description provided for @embassyTopologySelectionHint.
  ///
  /// In en, this message translates to:
  /// **'Select a node or connection on the map to inspect and act on it.'**
  String get embassyTopologySelectionHint;

  /// No description provided for @embassyTopologyPanelsCopyAddress.
  ///
  /// In en, this message translates to:
  /// **'Copy address'**
  String get embassyTopologyPanelsCopyAddress;

  /// No description provided for @embassyTopologyPanelsNodeActions.
  ///
  /// In en, this message translates to:
  /// **'Node actions'**
  String get embassyTopologyPanelsNodeActions;

  /// No description provided for @embassyTopologyPanelsVerifyAudit.
  ///
  /// In en, this message translates to:
  /// **'Verify audit'**
  String get embassyTopologyPanelsVerifyAudit;

  /// No description provided for @embassyTopologyPanelsLiveEvents.
  ///
  /// In en, this message translates to:
  /// **'Live events'**
  String get embassyTopologyPanelsLiveEvents;

  /// No description provided for @embassyTopologyPanelsSelected.
  ///
  /// In en, this message translates to:
  /// **'Selected'**
  String get embassyTopologyPanelsSelected;

  /// No description provided for @embassyTopologyPanelsOkCountTotalOk.
  ///
  /// In en, this message translates to:
  /// **'{okCount}/{total} ok'**
  String embassyTopologyPanelsOkCountTotalOk(Object okCount, Object total);

  /// No description provided for @embassyTopologyPanelsComponentHealth.
  ///
  /// In en, this message translates to:
  /// **'Component health'**
  String get embassyTopologyPanelsComponentHealth;

  /// No description provided for @embassyTopologyPanelsWaitingForEvents.
  ///
  /// In en, this message translates to:
  /// **'Waiting for events'**
  String get embassyTopologyPanelsWaitingForEvents;

  /// No description provided for @embassyTopologyPanelsNodeWallet.
  ///
  /// In en, this message translates to:
  /// **'Node wallet'**
  String get embassyTopologyPanelsNodeWallet;

  /// No description provided for @embassyTopologyPanelsKeyVersionVKeyVersion.
  ///
  /// In en, this message translates to:
  /// **'Key version · v{keyVersion}'**
  String embassyTopologyPanelsKeyVersionVKeyVersion(Object keyVersion);

  /// No description provided for @embassyTopologyPanelsAddAsManagedSession.
  ///
  /// In en, this message translates to:
  /// **'Add as managed session'**
  String get embassyTopologyPanelsAddAsManagedSession;

  /// No description provided for @embassyTopologyPanelsOpenInPartners.
  ///
  /// In en, this message translates to:
  /// **'Open in Partners'**
  String get embassyTopologyPanelsOpenInPartners;

  /// No description provided for @embassyTopologyPanelsViewAgreements.
  ///
  /// In en, this message translates to:
  /// **'View agreements'**
  String get embassyTopologyPanelsViewAgreements;

  /// No description provided for @embassyTopologyNoLinks.
  ///
  /// In en, this message translates to:
  /// **'No active agreements or tool links between these nodes yet.'**
  String get embassyTopologyNoLinks;

  /// No description provided for @embassyTopologyPanelsCopy.
  ///
  /// In en, this message translates to:
  /// **'Copy'**
  String get embassyTopologyPanelsCopy;

  /// No description provided for @embassyTopologyHttpsExample.
  ///
  /// In en, this message translates to:
  /// **'Only an exact HTTPS origin is accepted (e.g. https://node-b.example:8443).'**
  String get embassyTopologyHttpsExample;

  /// No description provided for @embassyTopologyPanelsThisNodeIsAlreadyOnTheMap.
  ///
  /// In en, this message translates to:
  /// **'This node is already on the map.'**
  String get embassyTopologyPanelsThisNodeIsAlreadyOnTheMap;

  /// No description provided for @embassyTopologyOriginHint.
  ///
  /// In en, this message translates to:
  /// **'Enter the exact HTTPS origin of another Embassy node to manage.'**
  String get embassyTopologyOriginHint;

  /// No description provided for @embassyTopologyPanelsNodeHTTPSOrigin.
  ///
  /// In en, this message translates to:
  /// **'Node HTTPS origin'**
  String get embassyTopologyPanelsNodeHTTPSOrigin;

  /// No description provided for @embassyTopologyPanelsAddToMap.
  ///
  /// In en, this message translates to:
  /// **'Add to map'**
  String get embassyTopologyPanelsAddToMap;

  /// No description provided for @embassyChatActionsExportAudit.
  ///
  /// In en, this message translates to:
  /// **'Export Audit'**
  String get embassyChatActionsExportAudit;

  /// No description provided for @embassyChatActionsDownload.
  ///
  /// In en, this message translates to:
  /// **'Download'**
  String get embassyChatActionsDownload;

  /// No description provided for @embassyChatActionsPairPeer.
  ///
  /// In en, this message translates to:
  /// **'Pair Peer'**
  String get embassyChatActionsPairPeer;

  /// No description provided for @embassyChatActionsConfirmPeer.
  ///
  /// In en, this message translates to:
  /// **'Confirm Peer'**
  String get embassyChatActionsConfirmPeer;

  /// No description provided for @embassyChatActionsRevokePeer.
  ///
  /// In en, this message translates to:
  /// **'Revoke Peer'**
  String get embassyChatActionsRevokePeer;

  /// No description provided for @embassyChatActionsSaveTemplate.
  ///
  /// In en, this message translates to:
  /// **'Save Template'**
  String get embassyChatActionsSaveTemplate;

  /// No description provided for @embassyChatActionsEditTemplate.
  ///
  /// In en, this message translates to:
  /// **'Edit Template'**
  String get embassyChatActionsEditTemplate;

  /// No description provided for @embassyChatActionsArchiveTemplate.
  ///
  /// In en, this message translates to:
  /// **'Archive template'**
  String get embassyChatActionsArchiveTemplate;

  /// No description provided for @embassyChatActionsRestoreTemplate.
  ///
  /// In en, this message translates to:
  /// **'Restore template'**
  String get embassyChatActionsRestoreTemplate;

  /// No description provided for @embassyChatActionsProposeAgreement.
  ///
  /// In en, this message translates to:
  /// **'Propose Agreement'**
  String get embassyChatActionsProposeAgreement;

  /// No description provided for @embassyChatActionsDecideAgreement.
  ///
  /// In en, this message translates to:
  /// **'Decide Agreement'**
  String get embassyChatActionsDecideAgreement;

  /// No description provided for @embassyChatActionsAgreementLore.
  ///
  /// In en, this message translates to:
  /// **'Agreement Lore'**
  String get embassyChatActionsAgreementLore;

  /// No description provided for @embassyChatActionsBindAgent.
  ///
  /// In en, this message translates to:
  /// **'Bind Agent'**
  String get embassyChatActionsBindAgent;

  /// No description provided for @embassyChatActionsTrigger.
  ///
  /// In en, this message translates to:
  /// **'Trigger'**
  String get embassyChatActionsTrigger;

  /// No description provided for @embassyChatActionsDecideReport.
  ///
  /// In en, this message translates to:
  /// **'Decide Report'**
  String get embassyChatActionsDecideReport;

  /// No description provided for @embassyChatActionsRetryDelivery.
  ///
  /// In en, this message translates to:
  /// **'Retry Delivery'**
  String get embassyChatActionsRetryDelivery;

  /// No description provided for @embassyChatActionsDispute.
  ///
  /// In en, this message translates to:
  /// **'Dispute'**
  String get embassyChatActionsDispute;

  /// No description provided for @embassyChatActionsAddLore.
  ///
  /// In en, this message translates to:
  /// **'Add Lore'**
  String get embassyChatActionsAddLore;

  /// No description provided for @embassyChatActionsRemoveLore.
  ///
  /// In en, this message translates to:
  /// **'Remove Lore'**
  String get embassyChatActionsRemoveLore;

  /// No description provided for @embassyChatActionsCreateLink.
  ///
  /// In en, this message translates to:
  /// **'Create Link'**
  String get embassyChatActionsCreateLink;

  /// No description provided for @embassyChatActionsDecideLink.
  ///
  /// In en, this message translates to:
  /// **'Decide Link'**
  String get embassyChatActionsDecideLink;

  /// No description provided for @embassyChatActionsGrantLink.
  ///
  /// In en, this message translates to:
  /// **'Grant Link'**
  String get embassyChatActionsGrantLink;

  /// No description provided for @embassyChatActionsRevokeLink.
  ///
  /// In en, this message translates to:
  /// **'Revoke Link'**
  String get embassyChatActionsRevokeLink;

  /// No description provided for @embassyChatActionsAttachScope.
  ///
  /// In en, this message translates to:
  /// **'Attach Scope'**
  String get embassyChatActionsAttachScope;

  /// No description provided for @embassyChatActionsCreateJob.
  ///
  /// In en, this message translates to:
  /// **'Create Job'**
  String get embassyChatActionsCreateJob;

  /// No description provided for @embassyChatActionsCancelJob.
  ///
  /// In en, this message translates to:
  /// **'Cancel Job'**
  String get embassyChatActionsCancelJob;

  /// No description provided for @embassyChatActionsDecideJob.
  ///
  /// In en, this message translates to:
  /// **'Decide Job'**
  String get embassyChatActionsDecideJob;

  /// No description provided for @embassyChatActionsSavePolicy.
  ///
  /// In en, this message translates to:
  /// **'Save Policy'**
  String get embassyChatActionsSavePolicy;

  /// No description provided for @embassyChatActionsDeletePolicy.
  ///
  /// In en, this message translates to:
  /// **'Delete Policy'**
  String get embassyChatActionsDeletePolicy;

  /// No description provided for @embassyChatActionsDiscover.
  ///
  /// In en, this message translates to:
  /// **'Discover'**
  String get embassyChatActionsDiscover;

  /// No description provided for @embassyChatActionsImportSpec.
  ///
  /// In en, this message translates to:
  /// **'Import Spec'**
  String get embassyChatActionsImportSpec;

  /// No description provided for @embassyChatActionsConfirmImport.
  ///
  /// In en, this message translates to:
  /// **'Confirm Import'**
  String get embassyChatActionsConfirmImport;

  /// No description provided for @embassyChatActionsApproveResync.
  ///
  /// In en, this message translates to:
  /// **'Approve Resync'**
  String get embassyChatActionsApproveResync;

  /// No description provided for @embassyChatActionsResyncService.
  ///
  /// In en, this message translates to:
  /// **'Resync service'**
  String get embassyChatActionsResyncService;

  /// No description provided for @embassyChatActionsChangeServiceAuthentication.
  ///
  /// In en, this message translates to:
  /// **'Change service authentication'**
  String get embassyChatActionsChangeServiceAuthentication;

  /// No description provided for @embassyChatActionsUpdateTool.
  ///
  /// In en, this message translates to:
  /// **'Update Tool'**
  String get embassyChatActionsUpdateTool;

  /// No description provided for @embassyChatActionsTestTool.
  ///
  /// In en, this message translates to:
  /// **'Test Tool'**
  String get embassyChatActionsTestTool;

  /// No description provided for @embassyChatActionsUpdateSettings.
  ///
  /// In en, this message translates to:
  /// **'Update Settings'**
  String get embassyChatActionsUpdateSettings;

  /// No description provided for @embassyChatActionsTestModel.
  ///
  /// In en, this message translates to:
  /// **'Test Model'**
  String get embassyChatActionsTestModel;

  /// No description provided for @embassyChatActionsChangeOfficer.
  ///
  /// In en, this message translates to:
  /// **'Change Officer'**
  String get embassyChatActionsChangeOfficer;

  /// No description provided for @embassyChatActionsCancelOfficer.
  ///
  /// In en, this message translates to:
  /// **'Cancel Officer'**
  String get embassyChatActionsCancelOfficer;

  /// No description provided for @embassyChatActionsFreeze.
  ///
  /// In en, this message translates to:
  /// **'Freeze'**
  String get embassyChatActionsFreeze;

  /// No description provided for @embassyChatActionsUpdateNode.
  ///
  /// In en, this message translates to:
  /// **'Update Node'**
  String get embassyChatActionsUpdateNode;

  /// No description provided for @embassyChatActionsRotateKey.
  ///
  /// In en, this message translates to:
  /// **'Rotate Key'**
  String get embassyChatActionsRotateKey;

  /// No description provided for @embassyChatActionsDeregister.
  ///
  /// In en, this message translates to:
  /// **'Deregister'**
  String get embassyChatActionsDeregister;

  /// No description provided for @embassyChatEditorHealth.
  ///
  /// In en, this message translates to:
  /// **'Health'**
  String get embassyChatEditorHealth;

  /// No description provided for @embassyChatEditorIdentity.
  ///
  /// In en, this message translates to:
  /// **'Identity'**
  String get embassyChatEditorIdentity;

  /// No description provided for @embassyChatEditorOverview.
  ///
  /// In en, this message translates to:
  /// **'Overview'**
  String get embassyChatEditorOverview;

  /// No description provided for @embassyChatEditorOfficers.
  ///
  /// In en, this message translates to:
  /// **'Officers'**
  String get embassyChatEditorOfficers;

  /// No description provided for @embassyChatEditorPeers.
  ///
  /// In en, this message translates to:
  /// **'Peers'**
  String get embassyChatEditorPeers;

  /// No description provided for @embassyChatEditorDirectory.
  ///
  /// In en, this message translates to:
  /// **'Directory'**
  String get embassyChatEditorDirectory;

  /// No description provided for @embassyChatEditorCapabilities.
  ///
  /// In en, this message translates to:
  /// **'Capabilities'**
  String get embassyChatEditorCapabilities;

  /// No description provided for @embassyChatEditorPendingJobs.
  ///
  /// In en, this message translates to:
  /// **'Pending Jobs'**
  String get embassyChatEditorPendingJobs;

  /// No description provided for @embassyChatEditorJob.
  ///
  /// In en, this message translates to:
  /// **'Job'**
  String get embassyChatEditorJob;

  /// No description provided for @embassyChatEditorVersions.
  ///
  /// In en, this message translates to:
  /// **'Versions'**
  String get embassyChatEditorVersions;

  /// No description provided for @embassyChatEditorWorkspace.
  ///
  /// In en, this message translates to:
  /// **'Workspace'**
  String get embassyChatEditorWorkspace;

  /// No description provided for @embassyChatEditorAgreement.
  ///
  /// In en, this message translates to:
  /// **'Agreement'**
  String get embassyChatEditorAgreement;

  /// No description provided for @embassyChatEditorAssignments.
  ///
  /// In en, this message translates to:
  /// **'Assignments'**
  String get embassyChatEditorAssignments;

  /// No description provided for @embassyChatEditorRun.
  ///
  /// In en, this message translates to:
  /// **'Run'**
  String get embassyChatEditorRun;

  /// No description provided for @embassyChatEditorApproval.
  ///
  /// In en, this message translates to:
  /// **'Approval'**
  String get embassyChatEditorApproval;

  /// No description provided for @embassyChatEditorOutbox.
  ///
  /// In en, this message translates to:
  /// **'Outbox'**
  String get embassyChatEditorOutbox;

  /// No description provided for @embassyChatEditorInbound.
  ///
  /// In en, this message translates to:
  /// **'Inbound'**
  String get embassyChatEditorInbound;

  /// No description provided for @embassyChatEditorReport.
  ///
  /// In en, this message translates to:
  /// **'Report'**
  String get embassyChatEditorReport;

  /// No description provided for @embassyChatEditorReportPreview.
  ///
  /// In en, this message translates to:
  /// **'Report preview'**
  String get embassyChatEditorReportPreview;

  /// No description provided for @embassyChatEditorSearchLore.
  ///
  /// In en, this message translates to:
  /// **'Search Lore'**
  String get embassyChatEditorSearchLore;

  /// No description provided for @embassyChatEditorAudit.
  ///
  /// In en, this message translates to:
  /// **'Audit'**
  String get embassyChatEditorAudit;

  /// No description provided for @embassyChatEditorDevices.
  ///
  /// In en, this message translates to:
  /// **'Devices'**
  String get embassyChatEditorDevices;

  /// No description provided for @embassyChatEditorVerifyAudit.
  ///
  /// In en, this message translates to:
  /// **'Verify Audit'**
  String get embassyChatEditorVerifyAudit;

  /// No description provided for @embassyChatResultID.
  ///
  /// In en, this message translates to:
  /// **'ID'**
  String get embassyChatResultID;

  /// No description provided for @embassyChatResultEnvelope.
  ///
  /// In en, this message translates to:
  /// **'Envelope'**
  String get embassyChatResultEnvelope;

  /// No description provided for @embassyChatResultAssignment.
  ///
  /// In en, this message translates to:
  /// **'Assignment'**
  String get embassyChatResultAssignment;

  /// No description provided for @embassyChatResultAgent.
  ///
  /// In en, this message translates to:
  /// **'Agent'**
  String get embassyChatResultAgent;

  /// No description provided for @embassyChatResultPeer.
  ///
  /// In en, this message translates to:
  /// **'Peer'**
  String get embassyChatResultPeer;

  /// No description provided for @embassyChatResultAddress.
  ///
  /// In en, this message translates to:
  /// **'Address'**
  String get embassyChatResultAddress;

  /// No description provided for @embassyChatResultEndpoint.
  ///
  /// In en, this message translates to:
  /// **'Endpoint'**
  String get embassyChatResultEndpoint;

  /// No description provided for @embassyChatResultTitle.
  ///
  /// In en, this message translates to:
  /// **'Title'**
  String get embassyChatResultTitle;

  /// No description provided for @embassyChatResultMaxAttempts.
  ///
  /// In en, this message translates to:
  /// **'Max attempts'**
  String get embassyChatResultMaxAttempts;

  /// No description provided for @embassyChatResultLastError.
  ///
  /// In en, this message translates to:
  /// **'Last error'**
  String get embassyChatResultLastError;

  /// No description provided for @embassyChatResultFailureReason.
  ///
  /// In en, this message translates to:
  /// **'Failure reason'**
  String get embassyChatResultFailureReason;

  /// No description provided for @embassyChatResultTotal.
  ///
  /// In en, this message translates to:
  /// **'Total'**
  String get embassyChatResultTotal;

  /// No description provided for @embassyChatResultCount.
  ///
  /// In en, this message translates to:
  /// **'Count'**
  String get embassyChatResultCount;

  /// No description provided for @embassyChatResultVersion.
  ///
  /// In en, this message translates to:
  /// **'Version'**
  String get embassyChatResultVersion;

  /// No description provided for @embassyChatResultCreated.
  ///
  /// In en, this message translates to:
  /// **'Created'**
  String get embassyChatResultCreated;

  /// No description provided for @embassyChatResultStarted.
  ///
  /// In en, this message translates to:
  /// **'Started'**
  String get embassyChatResultStarted;

  /// No description provided for @embassyChatResultFinished.
  ///
  /// In en, this message translates to:
  /// **'Finished'**
  String get embassyChatResultFinished;

  /// No description provided for @embassyChatResultChecked.
  ///
  /// In en, this message translates to:
  /// **'Checked'**
  String get embassyChatResultChecked;

  /// No description provided for @embassyChatResultNextAttempt.
  ///
  /// In en, this message translates to:
  /// **'Next attempt'**
  String get embassyChatResultNextAttempt;

  /// No description provided for @embassyChatResultTime.
  ///
  /// In en, this message translates to:
  /// **'Time'**
  String get embassyChatResultTime;

  /// No description provided for @embassyChatResultActor.
  ///
  /// In en, this message translates to:
  /// **'Actor'**
  String get embassyChatResultActor;

  /// No description provided for @embassyChatResultAccept.
  ///
  /// In en, this message translates to:
  /// **'Accept'**
  String get embassyChatResultAccept;

  /// No description provided for @embassyChatResultApprove.
  ///
  /// In en, this message translates to:
  /// **'Approve'**
  String get embassyChatResultApprove;

  /// No description provided for @embassyChatResultDryRun.
  ///
  /// In en, this message translates to:
  /// **'Dry run'**
  String get embassyChatResultDryRun;

  /// No description provided for @embassyChatResultChainRPC.
  ///
  /// In en, this message translates to:
  /// **'Chain RPC'**
  String get embassyChatResultChainRPC;

  /// No description provided for @embassyChatResultTerms.
  ///
  /// In en, this message translates to:
  /// **'Terms'**
  String get embassyChatResultTerms;

  /// No description provided for @embassyChatResultCallsPerHour.
  ///
  /// In en, this message translates to:
  /// **'Calls per hour'**
  String get embassyChatResultCallsPerHour;

  /// No description provided for @embassyChatResultOK.
  ///
  /// In en, this message translates to:
  /// **'OK'**
  String get embassyChatResultOK;

  /// No description provided for @embassyChatResultDegraded.
  ///
  /// In en, this message translates to:
  /// **'Degraded'**
  String get embassyChatResultDegraded;

  /// No description provided for @embassyChatResultDown.
  ///
  /// In en, this message translates to:
  /// **'Down'**
  String get embassyChatResultDown;

  /// No description provided for @embassyChatResultHasViolations.
  ///
  /// In en, this message translates to:
  /// **'Has violations'**
  String get embassyChatResultHasViolations;

  /// No description provided for @embassyChatResultDisputed.
  ///
  /// In en, this message translates to:
  /// **'Disputed'**
  String get embassyChatResultDisputed;

  /// No description provided for @embassyUiLanguage.
  ///
  /// In en, this message translates to:
  /// **'Language'**
  String get embassyUiLanguage;

  /// No description provided for @embassyUiEnglish.
  ///
  /// In en, this message translates to:
  /// **'English'**
  String get embassyUiEnglish;

  /// No description provided for @embassyUiTurkish.
  ///
  /// In en, this message translates to:
  /// **'Türkçe'**
  String get embassyUiTurkish;

  /// No description provided for @embassyUiSortNewest.
  ///
  /// In en, this message translates to:
  /// **'Newest first · Switch to oldest first'**
  String get embassyUiSortNewest;

  /// No description provided for @embassyUiSortOldest.
  ///
  /// In en, this message translates to:
  /// **'Oldest first · Switch to newest first'**
  String get embassyUiSortOldest;

  /// No description provided for @embassyUiDaily.
  ///
  /// In en, this message translates to:
  /// **'Every day {time}'**
  String embassyUiDaily(Object time);

  /// No description provided for @embassyUiWeekdays.
  ///
  /// In en, this message translates to:
  /// **'Weekdays {time}'**
  String embassyUiWeekdays(Object time);

  /// No description provided for @embassyUiWeekly.
  ///
  /// In en, this message translates to:
  /// **'Every {days} {time}'**
  String embassyUiWeekly(Object days, Object time);

  /// No description provided for @embassyUiDays.
  ///
  /// In en, this message translates to:
  /// **'{value} d'**
  String embassyUiDays(Object value);

  /// No description provided for @embassyUiHours.
  ///
  /// In en, this message translates to:
  /// **'{value} h'**
  String embassyUiHours(Object value);

  /// No description provided for @embassyUiMinutes.
  ///
  /// In en, this message translates to:
  /// **'{value} min'**
  String embassyUiMinutes(Object value);

  /// No description provided for @embassyUiSeconds.
  ///
  /// In en, this message translates to:
  /// **'{value} s'**
  String embassyUiSeconds(Object value);

  /// No description provided for @embassyUiUntil.
  ///
  /// In en, this message translates to:
  /// **'in {parts}'**
  String embassyUiUntil(Object parts);

  /// No description provided for @embassyUiConfidential.
  ///
  /// In en, this message translates to:
  /// **'Confidential · {name}'**
  String embassyUiConfidential(Object name);

  /// No description provided for @embassyUiCidrIndex.
  ///
  /// In en, this message translates to:
  /// **'CIDR {index}'**
  String embassyUiCidrIndex(Object index);

  /// No description provided for @embassyUiCredentials.
  ///
  /// In en, this message translates to:
  /// **'Username:password'**
  String get embassyUiCredentials;

  /// No description provided for @embassyUiNodeUrl.
  ///
  /// In en, this message translates to:
  /// **'https://node.example:8098'**
  String get embassyUiNodeUrl;

  /// No description provided for @embassyUiPeerUrl.
  ///
  /// In en, this message translates to:
  /// **'https://node-b.example:8443'**
  String get embassyUiPeerUrl;

  /// No description provided for @embassyUiNetworkExample.
  ///
  /// In en, this message translates to:
  /// **'172.20.0.0/16'**
  String get embassyUiNetworkExample;

  /// No description provided for @embassyUiAppTitle.
  ///
  /// In en, this message translates to:
  /// **'Embassy'**
  String get embassyUiAppTitle;

  /// No description provided for @embassyErrorAdminCannotApprove.
  ///
  /// In en, this message translates to:
  /// **'Administrators and Operators are not permitted to approve reports.'**
  String get embassyErrorAdminCannotApprove;

  /// No description provided for @embassyErrorAdminCannotApproveNext.
  ///
  /// In en, this message translates to:
  /// **'Sign in with an on-chain registered Officer wallet.'**
  String get embassyErrorAdminCannotApproveNext;

  /// No description provided for @embassyErrorAgreementNotActive.
  ///
  /// In en, this message translates to:
  /// **'Agreement is not active.'**
  String get embassyErrorAgreementNotActive;

  /// No description provided for @embassyErrorAgreementNotActiveNext.
  ///
  /// In en, this message translates to:
  /// **'Check status/validity.'**
  String get embassyErrorAgreementNotActiveNext;

  /// No description provided for @embassyErrorAuthFailed.
  ///
  /// In en, this message translates to:
  /// **'Authentication failed.'**
  String get embassyErrorAuthFailed;

  /// No description provided for @embassyErrorAuthFailedNext.
  ///
  /// In en, this message translates to:
  /// **'Reconnect wallet and retry.'**
  String get embassyErrorAuthFailedNext;

  /// No description provided for @embassyErrorBadRequest.
  ///
  /// In en, this message translates to:
  /// **'Invalid request payload or parameters.'**
  String get embassyErrorBadRequest;

  /// No description provided for @embassyErrorBadRequestNext.
  ///
  /// In en, this message translates to:
  /// **'Verify request fields and retry.'**
  String get embassyErrorBadRequestNext;

  /// No description provided for @embassyErrorChainWritesDisabled.
  ///
  /// In en, this message translates to:
  /// **'Chain writes are off on this server.'**
  String get embassyErrorChainWritesDisabled;

  /// No description provided for @embassyErrorChainWritesDisabledNext.
  ///
  /// In en, this message translates to:
  /// **'Start the chain worker (USE_TEMPORAL=true) and retry.'**
  String get embassyErrorChainWritesDisabledNext;

  /// No description provided for @embassyErrorConfigInvalid.
  ///
  /// In en, this message translates to:
  /// **'Node configuration is invalid.'**
  String get embassyErrorConfigInvalid;

  /// No description provided for @embassyErrorConfigInvalidNext.
  ///
  /// In en, this message translates to:
  /// **'Fix the setting named in the node log and restart the node.'**
  String get embassyErrorConfigInvalidNext;

  /// No description provided for @embassyErrorConflict.
  ///
  /// In en, this message translates to:
  /// **'The request conflicts with the current state.'**
  String get embassyErrorConflict;

  /// No description provided for @embassyErrorConflictNext.
  ///
  /// In en, this message translates to:
  /// **'Reload the item and try again.'**
  String get embassyErrorConflictNext;

  /// No description provided for @embassyErrorContractRevert.
  ///
  /// In en, this message translates to:
  /// **'The smart contract rejected this transaction.'**
  String get embassyErrorContractRevert;

  /// No description provided for @embassyErrorContractRevertNext.
  ///
  /// In en, this message translates to:
  /// **'Check node, agreement, and signature state, then retry.'**
  String get embassyErrorContractRevertNext;

  /// No description provided for @embassyErrorDryRunRequired.
  ///
  /// In en, this message translates to:
  /// **'The bound agent has not passed its dry run yet.'**
  String get embassyErrorDryRunRequired;

  /// No description provided for @embassyErrorDryRunRequiredNext.
  ///
  /// In en, this message translates to:
  /// **'Run the dry run and fix what it reports before scheduling.'**
  String get embassyErrorDryRunRequiredNext;

  /// No description provided for @embassyErrorForbidden.
  ///
  /// In en, this message translates to:
  /// **'You are not allowed to do this.'**
  String get embassyErrorForbidden;

  /// No description provided for @embassyErrorForbiddenNext.
  ///
  /// In en, this message translates to:
  /// **'Sign in with an account that has the required permission.'**
  String get embassyErrorForbiddenNext;

  /// No description provided for @embassyErrorForbiddenRoute.
  ///
  /// In en, this message translates to:
  /// **'Route is not accessible on this port.'**
  String get embassyErrorForbiddenRoute;

  /// No description provided for @embassyErrorForbiddenRouteNext.
  ///
  /// In en, this message translates to:
  /// **'Use the designated port for this endpoint.'**
  String get embassyErrorForbiddenRouteNext;

  /// No description provided for @embassyErrorHashMismatch.
  ///
  /// In en, this message translates to:
  /// **'Report does not match the anchored hash.'**
  String get embassyErrorHashMismatch;

  /// No description provided for @embassyErrorHashMismatchNext.
  ///
  /// In en, this message translates to:
  /// **'Dispute raised automatically.'**
  String get embassyErrorHashMismatchNext;

  /// No description provided for @embassyErrorInsufficientGas.
  ///
  /// In en, this message translates to:
  /// **'The node wallet does not have enough native gas to pay for this transaction.'**
  String get embassyErrorInsufficientGas;

  /// No description provided for @embassyErrorInsufficientGasNext.
  ///
  /// In en, this message translates to:
  /// **'Fund the node operator wallet with MON and retry.'**
  String get embassyErrorInsufficientGasNext;

  /// No description provided for @embassyErrorInternal.
  ///
  /// In en, this message translates to:
  /// **'An internal node error occurred.'**
  String get embassyErrorInternal;

  /// No description provided for @embassyErrorInternalNext.
  ///
  /// In en, this message translates to:
  /// **'Check node logs with the request ID.'**
  String get embassyErrorInternalNext;

  /// No description provided for @embassyErrorJobRejected.
  ///
  /// In en, this message translates to:
  /// **'The recipient rejected the job.'**
  String get embassyErrorJobRejected;

  /// No description provided for @embassyErrorJobRejectedNext.
  ///
  /// In en, this message translates to:
  /// **'Contact the recipient\'s operator.'**
  String get embassyErrorJobRejectedNext;

  /// No description provided for @embassyErrorJobRejectedBlobFetch.
  ///
  /// In en, this message translates to:
  /// **'Rejected: the recipient could not fetch or verify the payload.'**
  String get embassyErrorJobRejectedBlobFetch;

  /// No description provided for @embassyErrorJobRejectedBlobFetchNext.
  ///
  /// In en, this message translates to:
  /// **'Check this node\'s blob endpoint and send again.'**
  String get embassyErrorJobRejectedBlobFetchNext;

  /// No description provided for @embassyErrorJobRejectedDuplicateBlob.
  ///
  /// In en, this message translates to:
  /// **'Rejected: the same payload was already sent.'**
  String get embassyErrorJobRejectedDuplicateBlob;

  /// No description provided for @embassyErrorJobRejectedDuplicateBlobNext.
  ///
  /// In en, this message translates to:
  /// **'Send a new job instead of repeating the old one.'**
  String get embassyErrorJobRejectedDuplicateBlobNext;

  /// No description provided for @embassyErrorJobRejectedKeyRevoked.
  ///
  /// In en, this message translates to:
  /// **'Rejected: the recipient revoked the key used for this job.'**
  String get embassyErrorJobRejectedKeyRevoked;

  /// No description provided for @embassyErrorJobRejectedKeyRevokedNext.
  ///
  /// In en, this message translates to:
  /// **'Refresh the peer and send the job again.'**
  String get embassyErrorJobRejectedKeyRevokedNext;

  /// No description provided for @embassyErrorJobRejectedLink.
  ///
  /// In en, this message translates to:
  /// **'Rejected: the link was not active for this job.'**
  String get embassyErrorJobRejectedLink;

  /// No description provided for @embassyErrorJobRejectedLinkNext.
  ///
  /// In en, this message translates to:
  /// **'Check the link with this peer and send again.'**
  String get embassyErrorJobRejectedLinkNext;

  /// No description provided for @embassyErrorJobRejectedOfficer.
  ///
  /// In en, this message translates to:
  /// **'Rejected by the recipient\'s Officer.'**
  String get embassyErrorJobRejectedOfficer;

  /// No description provided for @embassyErrorJobRejectedOfficerNext.
  ///
  /// In en, this message translates to:
  /// **'Read the Officer\'s note and contact the recipient.'**
  String get embassyErrorJobRejectedOfficerNext;

  /// No description provided for @embassyErrorJobRejectedPolicyScope.
  ///
  /// In en, this message translates to:
  /// **'Rejected: the tool or arguments are outside the agreed scope.'**
  String get embassyErrorJobRejectedPolicyScope;

  /// No description provided for @embassyErrorJobRejectedPolicyScopeNext.
  ///
  /// In en, this message translates to:
  /// **'Ask the recipient to widen the link scope or policy.'**
  String get embassyErrorJobRejectedPolicyScopeNext;

  /// No description provided for @embassyErrorJobRejectedQuota.
  ///
  /// In en, this message translates to:
  /// **'Rejected: the recipient\'s quota or rate limit was reached.'**
  String get embassyErrorJobRejectedQuota;

  /// No description provided for @embassyErrorJobRejectedQuotaNext.
  ///
  /// In en, this message translates to:
  /// **'Wait and send the job again later.'**
  String get embassyErrorJobRejectedQuotaNext;

  /// No description provided for @embassyErrorJobRejectedSize.
  ///
  /// In en, this message translates to:
  /// **'Rejected: the job payload is too large.'**
  String get embassyErrorJobRejectedSize;

  /// No description provided for @embassyErrorJobRejectedSizeNext.
  ///
  /// In en, this message translates to:
  /// **'Send smaller arguments.'**
  String get embassyErrorJobRejectedSizeNext;

  /// No description provided for @embassyErrorJobState.
  ///
  /// In en, this message translates to:
  /// **'The job is no longer open for this action.'**
  String get embassyErrorJobState;

  /// No description provided for @embassyErrorJobStateNext.
  ///
  /// In en, this message translates to:
  /// **'Refresh the job; another decision already landed.'**
  String get embassyErrorJobStateNext;

  /// No description provided for @embassyErrorKeyStale.
  ///
  /// In en, this message translates to:
  /// **'The recipient rotated its encryption key.'**
  String get embassyErrorKeyStale;

  /// No description provided for @embassyErrorKeyStaleNext.
  ///
  /// In en, this message translates to:
  /// **'Refresh the peer and send the job again.'**
  String get embassyErrorKeyStaleNext;

  /// No description provided for @embassyErrorLinkNotActive.
  ///
  /// In en, this message translates to:
  /// **'No active link with this peer.'**
  String get embassyErrorLinkNotActive;

  /// No description provided for @embassyErrorLinkNotActiveNext.
  ///
  /// In en, this message translates to:
  /// **'Propose a link or ask the peer to accept it.'**
  String get embassyErrorLinkNotActiveNext;

  /// No description provided for @embassyErrorLinkState.
  ///
  /// In en, this message translates to:
  /// **'The link is not in a state that allows this.'**
  String get embassyErrorLinkState;

  /// No description provided for @embassyErrorLinkStateNext.
  ///
  /// In en, this message translates to:
  /// **'Refresh the link list and retry the step it shows.'**
  String get embassyErrorLinkStateNext;

  /// No description provided for @embassyErrorLlmBadAnswer.
  ///
  /// In en, this message translates to:
  /// **'The local model gave no usable answer.'**
  String get embassyErrorLlmBadAnswer;

  /// No description provided for @embassyErrorLlmBadAnswerNext.
  ///
  /// In en, this message translates to:
  /// **'Send the message again. If it keeps happening, word it differently.'**
  String get embassyErrorLlmBadAnswerNext;

  /// No description provided for @embassyErrorLlmUnreachable.
  ///
  /// In en, this message translates to:
  /// **'The local model did not respond.'**
  String get embassyErrorLlmUnreachable;

  /// No description provided for @embassyErrorLlmUnreachableNext.
  ///
  /// In en, this message translates to:
  /// **'It may be stopped or out of memory. Check Settings > LLM.'**
  String get embassyErrorLlmUnreachableNext;

  /// No description provided for @embassyErrorMethodNotAllowed.
  ///
  /// In en, this message translates to:
  /// **'This endpoint does not accept that HTTP method.'**
  String get embassyErrorMethodNotAllowed;

  /// No description provided for @embassyErrorMethodNotAllowedNext.
  ///
  /// In en, this message translates to:
  /// **'Use POST for JSON-RPC endpoints.'**
  String get embassyErrorMethodNotAllowedNext;

  /// No description provided for @embassyErrorNodeFrozen.
  ///
  /// In en, this message translates to:
  /// **'This node has been permanently frozen on-chain.'**
  String get embassyErrorNodeFrozen;

  /// No description provided for @embassyErrorNodeFrozenNext.
  ///
  /// In en, this message translates to:
  /// **'Deploy and register a new node wallet; frozen nodes cannot transact.'**
  String get embassyErrorNodeFrozenNext;

  /// No description provided for @embassyErrorNodeInactive.
  ///
  /// In en, this message translates to:
  /// **'This node is not active in the on-chain registry.'**
  String get embassyErrorNodeInactive;

  /// No description provided for @embassyErrorNodeInactiveNext.
  ///
  /// In en, this message translates to:
  /// **'Complete node registration or re-register the node before transacting.'**
  String get embassyErrorNodeInactiveNext;

  /// No description provided for @embassyErrorNotFound.
  ///
  /// In en, this message translates to:
  /// **'Requested resource was not found.'**
  String get embassyErrorNotFound;

  /// No description provided for @embassyErrorNotFoundNext.
  ///
  /// In en, this message translates to:
  /// **'Check the endpoint path and identifier.'**
  String get embassyErrorNotFoundNext;

  /// No description provided for @embassyErrorNotOfficer.
  ///
  /// In en, this message translates to:
  /// **'The signature does not come from an active Officer of this node.'**
  String get embassyErrorNotOfficer;

  /// No description provided for @embassyErrorNotOfficerNext.
  ///
  /// In en, this message translates to:
  /// **'Sign with an Officer wallet that is set on chain for this node.'**
  String get embassyErrorNotOfficerNext;

  /// No description provided for @embassyErrorNoToolCall.
  ///
  /// In en, this message translates to:
  /// **'The agent finished without calling any allowed tool.'**
  String get embassyErrorNoToolCall;

  /// No description provided for @embassyErrorNoToolCallNext.
  ///
  /// In en, this message translates to:
  /// **'Use a model that supports tool calls, then run again.'**
  String get embassyErrorNoToolCallNext;

  /// No description provided for @embassyErrorOfficerPendingChain.
  ///
  /// In en, this message translates to:
  /// **'Officer registration is awaiting finalized on-chain confirmation.'**
  String get embassyErrorOfficerPendingChain;

  /// No description provided for @embassyErrorOfficerPendingChainNext.
  ///
  /// In en, this message translates to:
  /// **'Wait for the OfficerSet transaction to finalize on Monad.'**
  String get embassyErrorOfficerPendingChainNext;

  /// No description provided for @embassyErrorOwnerMismatch.
  ///
  /// In en, this message translates to:
  /// **'The owner signature does not match the node\'s bound owner.'**
  String get embassyErrorOwnerMismatch;

  /// No description provided for @embassyErrorOwnerMismatchNext.
  ///
  /// In en, this message translates to:
  /// **'Sign with the wallet address bound as the owner of this node.'**
  String get embassyErrorOwnerMismatchNext;

  /// No description provided for @embassyErrorPassphraseIncorrect.
  ///
  /// In en, this message translates to:
  /// **'The vault passphrase is incorrect.'**
  String get embassyErrorPassphraseIncorrect;

  /// No description provided for @embassyErrorPassphraseIncorrectNext.
  ///
  /// In en, this message translates to:
  /// **'Enter the passphrase chosen during node setup.'**
  String get embassyErrorPassphraseIncorrectNext;

  /// No description provided for @embassyErrorPassphraseTooShort.
  ///
  /// In en, this message translates to:
  /// **'Vault passphrase must be at least 12 characters.'**
  String get embassyErrorPassphraseTooShort;

  /// No description provided for @embassyErrorPassphraseTooShortNext.
  ///
  /// In en, this message translates to:
  /// **'Choose a strong passphrase with 12 or more characters.'**
  String get embassyErrorPassphraseTooShortNext;

  /// No description provided for @embassyErrorPayloadTooLarge.
  ///
  /// In en, this message translates to:
  /// **'Request body exceeds the 2 MB limit.'**
  String get embassyErrorPayloadTooLarge;

  /// No description provided for @embassyErrorPayloadTooLargeNext.
  ///
  /// In en, this message translates to:
  /// **'Reduce the payload size below 2 MB and retry.'**
  String get embassyErrorPayloadTooLargeNext;

  /// No description provided for @embassyErrorPeerClockSkew.
  ///
  /// In en, this message translates to:
  /// **'The peer request time is more than 2 minutes off.'**
  String get embassyErrorPeerClockSkew;

  /// No description provided for @embassyErrorPeerClockSkewNext.
  ///
  /// In en, this message translates to:
  /// **'Synchronise the node clock (NTP) and retry.'**
  String get embassyErrorPeerClockSkewNext;

  /// No description provided for @embassyErrorPeerReplay.
  ///
  /// In en, this message translates to:
  /// **'This peer request was already received (replayed nonce).'**
  String get embassyErrorPeerReplay;

  /// No description provided for @embassyErrorPeerReplayNext.
  ///
  /// In en, this message translates to:
  /// **'Send the request again with a fresh nonce.'**
  String get embassyErrorPeerReplayNext;

  /// No description provided for @embassyErrorPeerUntrusted.
  ///
  /// In en, this message translates to:
  /// **'Peer is not trusted.'**
  String get embassyErrorPeerUntrusted;

  /// No description provided for @embassyErrorPeerUntrustedNext.
  ///
  /// In en, this message translates to:
  /// **'Pair the peer first.'**
  String get embassyErrorPeerUntrustedNext;

  /// No description provided for @embassyErrorQuotaExhausted.
  ///
  /// In en, this message translates to:
  /// **'Maximum number of runs reached.'**
  String get embassyErrorQuotaExhausted;

  /// No description provided for @embassyErrorQuotaExhaustedNext.
  ///
  /// In en, this message translates to:
  /// **'Propose a new agreement.'**
  String get embassyErrorQuotaExhaustedNext;

  /// No description provided for @embassyErrorRateLimited.
  ///
  /// In en, this message translates to:
  /// **'Rate limit exceeded for this IP address.'**
  String get embassyErrorRateLimited;

  /// No description provided for @embassyErrorRateLimitedNext.
  ///
  /// In en, this message translates to:
  /// **'Wait briefly before sending more requests.'**
  String get embassyErrorRateLimitedNext;

  /// No description provided for @embassyErrorReportVoid.
  ///
  /// In en, this message translates to:
  /// **'Agreement expired before decision.'**
  String get embassyErrorReportVoid;

  /// No description provided for @embassyErrorReportVoidNext.
  ///
  /// In en, this message translates to:
  /// **'—'**
  String get embassyErrorReportVoidNext;

  /// No description provided for @embassyErrorRerunLimitReached.
  ///
  /// In en, this message translates to:
  /// **'This report was already rerun 3 times.'**
  String get embassyErrorRerunLimitReached;

  /// No description provided for @embassyErrorRerunLimitReachedNext.
  ///
  /// In en, this message translates to:
  /// **'Reject it without a rerun, or adjust the binding and run again.'**
  String get embassyErrorRerunLimitReachedNext;

  /// No description provided for @embassyErrorRoleMissing.
  ///
  /// In en, this message translates to:
  /// **'This wallet has no role on this node.'**
  String get embassyErrorRoleMissing;

  /// No description provided for @embassyErrorRoleMissingNext.
  ///
  /// In en, this message translates to:
  /// **'Ask the Administrator.'**
  String get embassyErrorRoleMissingNext;

  /// No description provided for @embassyErrorRpcUnreachable.
  ///
  /// In en, this message translates to:
  /// **'Blockchain RPC is unreachable.'**
  String get embassyErrorRpcUnreachable;

  /// No description provided for @embassyErrorRpcUnreachableNext.
  ///
  /// In en, this message translates to:
  /// **'Check RPC URL in Settings.'**
  String get embassyErrorRpcUnreachableNext;

  /// No description provided for @embassyErrorRunLimitReached.
  ///
  /// In en, this message translates to:
  /// **'The agreement has used all of its runs.'**
  String get embassyErrorRunLimitReached;

  /// No description provided for @embassyErrorRunLimitReachedNext.
  ///
  /// In en, this message translates to:
  /// **'Propose a new agreement to continue.'**
  String get embassyErrorRunLimitReachedNext;

  /// No description provided for @embassyErrorScopeMismatch.
  ///
  /// In en, this message translates to:
  /// **'The tool list changed after you reviewed it.'**
  String get embassyErrorScopeMismatch;

  /// No description provided for @embassyErrorScopeMismatchNext.
  ///
  /// In en, this message translates to:
  /// **'Review the current tool list and decide again.'**
  String get embassyErrorScopeMismatchNext;

  /// No description provided for @embassyErrorServiceUnavailable.
  ///
  /// In en, this message translates to:
  /// **'This feature is not available right now.'**
  String get embassyErrorServiceUnavailable;

  /// No description provided for @embassyErrorServiceUnavailableNext.
  ///
  /// In en, this message translates to:
  /// **'Check the service configuration or try again later.'**
  String get embassyErrorServiceUnavailableNext;

  /// No description provided for @embassyErrorSetupInvalidState.
  ///
  /// In en, this message translates to:
  /// **'Setup operation is not permitted in the current node state.'**
  String get embassyErrorSetupInvalidState;

  /// No description provided for @embassyErrorSetupInvalidStateNext.
  ///
  /// In en, this message translates to:
  /// **'Check /setup/status and proceed from the active setup step.'**
  String get embassyErrorSetupInvalidStateNext;

  /// No description provided for @embassyErrorSignatureInvalid.
  ///
  /// In en, this message translates to:
  /// **'Signature could not be verified.'**
  String get embassyErrorSignatureInvalid;

  /// No description provided for @embassyErrorSignatureInvalidNext.
  ///
  /// In en, this message translates to:
  /// **'Sign again with the officer wallet.'**
  String get embassyErrorSignatureInvalidNext;

  /// No description provided for @embassyErrorSpecParse.
  ///
  /// In en, this message translates to:
  /// **'Specification could not be parsed.'**
  String get embassyErrorSpecParse;

  /// No description provided for @embassyErrorSpecParseNext.
  ///
  /// In en, this message translates to:
  /// **'Fix the spec and re-import.'**
  String get embassyErrorSpecParseNext;

  /// No description provided for @embassyErrorSsrfBlocked.
  ///
  /// In en, this message translates to:
  /// **'Target address is not allow-listed.'**
  String get embassyErrorSsrfBlocked;

  /// No description provided for @embassyErrorSsrfBlockedNext.
  ///
  /// In en, this message translates to:
  /// **'Add the range in Settings.'**
  String get embassyErrorSsrfBlockedNext;

  /// No description provided for @embassyErrorStorageFull.
  ///
  /// In en, this message translates to:
  /// **'Storage is full; operation refused.'**
  String get embassyErrorStorageFull;

  /// No description provided for @embassyErrorStorageFullNext.
  ///
  /// In en, this message translates to:
  /// **'Free disk space.'**
  String get embassyErrorStorageFullNext;

  /// No description provided for @embassyErrorTamperDetected.
  ///
  /// In en, this message translates to:
  /// **'The stored report no longer matches its approved and anchored hash; delivery stopped.'**
  String get embassyErrorTamperDetected;

  /// No description provided for @embassyErrorTamperDetectedNext.
  ///
  /// In en, this message translates to:
  /// **'Check the node storage and the audit log; the report must be produced again.'**
  String get embassyErrorTamperDetectedNext;

  /// No description provided for @embassyErrorTemplateInvalid.
  ///
  /// In en, this message translates to:
  /// **'The report template is invalid or its example does not match it.'**
  String get embassyErrorTemplateInvalid;

  /// No description provided for @embassyErrorTemplateInvalidNext.
  ///
  /// In en, this message translates to:
  /// **'Fix the schema or column list and the example record, then save again.'**
  String get embassyErrorTemplateInvalidNext;

  /// No description provided for @embassyErrorTermsMismatch.
  ///
  /// In en, this message translates to:
  /// **'Terms do not match the on-chain record.'**
  String get embassyErrorTermsMismatch;

  /// No description provided for @embassyErrorTermsMismatchNext.
  ///
  /// In en, this message translates to:
  /// **'Reject the proposal.'**
  String get embassyErrorTermsMismatchNext;

  /// No description provided for @embassyErrorToolConfidential.
  ///
  /// In en, this message translates to:
  /// **'A confidential tool cannot be in an agent\'s allow-list.'**
  String get embassyErrorToolConfidential;

  /// No description provided for @embassyErrorToolConfidentialNext.
  ///
  /// In en, this message translates to:
  /// **'Remove the tool from the allow-list or reclassify it in the tool catalogue.'**
  String get embassyErrorToolConfidentialNext;

  /// No description provided for @embassyErrorToolDenied.
  ///
  /// In en, this message translates to:
  /// **'Tool is not allowed for agents.'**
  String get embassyErrorToolDenied;

  /// No description provided for @embassyErrorToolDeniedNext.
  ///
  /// In en, this message translates to:
  /// **'Reclassify or choose another tool.'**
  String get embassyErrorToolDeniedNext;

  /// No description provided for @embassyErrorTxAmbiguous.
  ///
  /// In en, this message translates to:
  /// **'Transaction submission timed out or returned an ambiguous outcome.'**
  String get embassyErrorTxAmbiguous;

  /// No description provided for @embassyErrorTxAmbiguousNext.
  ///
  /// In en, this message translates to:
  /// **'Wait for confirmation and re-read chain state before retrying.'**
  String get embassyErrorTxAmbiguousNext;

  /// No description provided for @embassyErrorUnsupportedVersion.
  ///
  /// In en, this message translates to:
  /// **'Peer API version not supported.'**
  String get embassyErrorUnsupportedVersion;

  /// No description provided for @embassyErrorUnsupportedVersionNext.
  ///
  /// In en, this message translates to:
  /// **'Upgrade the node.'**
  String get embassyErrorUnsupportedVersionNext;

  /// No description provided for @embassyErrorUpstreamFailed.
  ///
  /// In en, this message translates to:
  /// **'An upstream service returned an error.'**
  String get embassyErrorUpstreamFailed;

  /// No description provided for @embassyErrorUpstreamFailedNext.
  ///
  /// In en, this message translates to:
  /// **'Try again later; if it persists, check the upstream service.'**
  String get embassyErrorUpstreamFailedNext;

  /// No description provided for @embassyErrorUpstreamTimeout.
  ///
  /// In en, this message translates to:
  /// **'An upstream service did not answer in time.'**
  String get embassyErrorUpstreamTimeout;

  /// No description provided for @embassyErrorUpstreamTimeoutNext.
  ///
  /// In en, this message translates to:
  /// **'Try again later.'**
  String get embassyErrorUpstreamTimeoutNext;

  /// No description provided for @embassyErrorVaultLocked.
  ///
  /// In en, this message translates to:
  /// **'The node vault is locked.'**
  String get embassyErrorVaultLocked;

  /// No description provided for @embassyErrorVaultLockedNext.
  ///
  /// In en, this message translates to:
  /// **'Unlock the vault with the node passphrase (POST /setup/unlock).'**
  String get embassyErrorVaultLockedNext;

  /// No description provided for @embassyErrorWalletBlocked.
  ///
  /// In en, this message translates to:
  /// **'Too many attempts.'**
  String get embassyErrorWalletBlocked;

  /// No description provided for @embassyErrorWalletBlockedNext.
  ///
  /// In en, this message translates to:
  /// **'Try again in 15 minutes.'**
  String get embassyErrorWalletBlockedNext;

  /// No description provided for @embassyDetailEndpointFormat.
  ///
  /// In en, this message translates to:
  /// **'LLM endpoint must be an HTTP(S) URL without credentials, query, or fragment'**
  String get embassyDetailEndpointFormat;

  /// No description provided for @embassyDetailSettings.
  ///
  /// In en, this message translates to:
  /// **'invalid dashboard settings'**
  String get embassyDetailSettings;

  /// No description provided for @embassyDetailProviderLocked.
  ///
  /// In en, this message translates to:
  /// **'LLM provider and endpoint are deployment settings when a deployment credential is configured'**
  String get embassyDetailProviderLocked;

  /// No description provided for @embassyDetailProviderUnknown.
  ///
  /// In en, this message translates to:
  /// **'unknown LLM provider'**
  String get embassyDetailProviderUnknown;

  /// No description provided for @embassyDetailCloudDisabled.
  ///
  /// In en, this message translates to:
  /// **'cloud LLM is disabled by deployment policy'**
  String get embassyDetailCloudDisabled;

  /// No description provided for @embassyDetailModelId.
  ///
  /// In en, this message translates to:
  /// **'invalid LLM model ID'**
  String get embassyDetailModelId;

  /// No description provided for @embassyDetailDataClass.
  ///
  /// In en, this message translates to:
  /// **'invalid default data class'**
  String get embassyDetailDataClass;

  /// No description provided for @embassyDetailCidr.
  ///
  /// In en, this message translates to:
  /// **'cidrs must contain valid IP prefixes'**
  String get embassyDetailCidr;

  /// No description provided for @embassyDetailModelTest.
  ///
  /// In en, this message translates to:
  /// **'invalid LLM test request'**
  String get embassyDetailModelTest;

  /// No description provided for @embassyDetailModelEndpoint.
  ///
  /// In en, this message translates to:
  /// **'invalid LLM endpoint'**
  String get embassyDetailModelEndpoint;

  /// No description provided for @embassyDetailIdentity.
  ///
  /// In en, this message translates to:
  /// **'supply one of displayName or blobEndpoint'**
  String get embassyDetailIdentity;

  /// No description provided for @embassyDetailDispute.
  ///
  /// In en, this message translates to:
  /// **'manual dispute requires a finalized receipt and a verified report that is not already disputed'**
  String get embassyDetailDispute;

  /// No description provided for @embassyDetailFileType.
  ///
  /// In en, this message translates to:
  /// **'Choose a .csv or .xlsx file.'**
  String get embassyDetailFileType;

  /// No description provided for @embassyDetailFileOldExcel.
  ///
  /// In en, this message translates to:
  /// **'This is an old .xls workbook. Save it as .xlsx in Excel and try again.'**
  String get embassyDetailFileOldExcel;

  /// No description provided for @embassyDetailFileMacros.
  ///
  /// In en, this message translates to:
  /// **'Workbooks with macros are not accepted. Save a copy as .xlsx and try again.'**
  String get embassyDetailFileMacros;

  /// No description provided for @embassyDetailFileEncrypted.
  ///
  /// In en, this message translates to:
  /// **'The workbook is password protected. Remove the password and try again.'**
  String get embassyDetailFileEncrypted;

  /// No description provided for @embassyDetailFileUnreadable.
  ///
  /// In en, this message translates to:
  /// **'The file is damaged or is not the type its name says.'**
  String get embassyDetailFileUnreadable;

  /// No description provided for @embassyDetailFileEmpty.
  ///
  /// In en, this message translates to:
  /// **'The file has no table.'**
  String get embassyDetailFileEmpty;

  /// No description provided for @embassyDetailFileTooLarge.
  ///
  /// In en, this message translates to:
  /// **'The file is too large: 5 MB, 50,000 rows and 200 columns at most. A few example rows are enough.'**
  String get embassyDetailFileTooLarge;

  /// No description provided for @embassyDetailFileSheet.
  ///
  /// In en, this message translates to:
  /// **'That sheet is not in the file or is empty.'**
  String get embassyDetailFileSheet;

  /// No description provided for @embassyDetailFileHeaderRow.
  ///
  /// In en, this message translates to:
  /// **'That row cannot be the header: it is empty or not in the file.'**
  String get embassyDetailFileHeaderRow;

  /// No description provided for @embassyUiJson.
  ///
  /// In en, this message translates to:
  /// **'JSON'**
  String get embassyUiJson;

  /// No description provided for @embassyUiText.
  ///
  /// In en, this message translates to:
  /// **'TEXT'**
  String get embassyUiText;

  /// No description provided for @embassyUiJsonObject.
  ///
  /// In en, this message translates to:
  /// **'JSON object'**
  String get embassyUiJsonObject;

  /// No description provided for @embassyUiUnix.
  ///
  /// In en, this message translates to:
  /// **'Unix (UTC)'**
  String get embassyUiUnix;

  /// No description provided for @embassyUiVersion.
  ///
  /// In en, this message translates to:
  /// **'v{number}'**
  String embassyUiVersion(Object number);

  /// No description provided for @embassyUiVersionTitle.
  ///
  /// In en, this message translates to:
  /// **'v{number} · {name}'**
  String embassyUiVersionTitle(Object number, Object name);

  /// No description provided for @embassyUiBytes.
  ///
  /// In en, this message translates to:
  /// **'{count} B'**
  String embassyUiBytes(Object count);

  /// No description provided for @embassyUiLatency.
  ///
  /// In en, this message translates to:
  /// **'{value} ms'**
  String embassyUiLatency(Object value);

  /// No description provided for @embassyUiChangeProject.
  ///
  /// In en, this message translates to:
  /// **'Change project'**
  String get embassyUiChangeProject;

  /// No description provided for @embassyUiMoveProject.
  ///
  /// In en, this message translates to:
  /// **'Move to project'**
  String get embassyUiMoveProject;

  /// No description provided for @embassyUiLoreId.
  ///
  /// In en, this message translates to:
  /// **'Lore #{id}'**
  String embassyUiLoreId(Object id);

  /// No description provided for @embassyUiLoreBound.
  ///
  /// In en, this message translates to:
  /// **'Bound Lore Knowledge Base #{id}'**
  String embassyUiLoreBound(Object id);

  /// No description provided for @embassyUiToolsBound.
  ///
  /// In en, this message translates to:
  /// **'Bound MCP Toolset: {slug}'**
  String embassyUiToolsBound(Object slug);

  /// No description provided for @embassyUiMoreRecords.
  ///
  /// In en, this message translates to:
  /// **'{count}+ records'**
  String embassyUiMoreRecords(Object count);

  /// No description provided for @embassyUiRollingQuota.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 job in the last hour} other{{count} jobs in the last hour}}'**
  String embassyUiRollingQuota(num count);

  /// No description provided for @embassyUiQuotaRemaining.
  ///
  /// In en, this message translates to:
  /// **'Remaining: {count}'**
  String embassyUiQuotaRemaining(Object count);

  /// No description provided for @embassyUiNextSlot.
  ///
  /// In en, this message translates to:
  /// **'Next slot: {date}'**
  String embassyUiNextSlot(Object date);

  /// No description provided for @embassyUiLastCheck.
  ///
  /// In en, this message translates to:
  /// **'Last check: {date}'**
  String embassyUiLastCheck(Object date);

  /// No description provided for @embassyUiAuditObjectHint.
  ///
  /// In en, this message translates to:
  /// **'Object / agreement id · Hash / Tx'**
  String get embassyUiAuditObjectHint;

  /// No description provided for @embassyUiBooleanHint.
  ///
  /// In en, this message translates to:
  /// **'true / false'**
  String get embassyUiBooleanHint;

  /// No description provided for @embassyUiFingerprint.
  ///
  /// In en, this message translates to:
  /// **'SHA-256 · v{version}\n{fingerprint}'**
  String embassyUiFingerprint(Object version, Object fingerprint);

  /// No description provided for @embassyUiUtc.
  ///
  /// In en, this message translates to:
  /// **'{value} · UTC'**
  String embassyUiUtc(Object value);

  /// No description provided for @embassyUiWebDescription.
  ///
  /// In en, this message translates to:
  /// **'Manage your organisation’s Embassy node, agreements, tools, jobs, reports and audit log.'**
  String get embassyUiWebDescription;

  /// No description provided for @embassyAuditEventsMismatch.
  ///
  /// In en, this message translates to:
  /// **'On-chain event mismatch ({event}): {detail}'**
  String embassyAuditEventsMismatch(String event, String detail);

  /// No description provided for @embassySettingsNotifPanelLabel.
  ///
  /// In en, this message translates to:
  /// **'Panel bell notifications'**
  String get embassySettingsNotifPanelLabel;

  /// No description provided for @embassySettingsNotifPanelDesc.
  ///
  /// In en, this message translates to:
  /// **'Show node notifications in the dashboard bell. Changes take effect immediately without restarting.'**
  String get embassySettingsNotifPanelDesc;

  /// No description provided for @embassySettingsNotifApprovalsLabel.
  ///
  /// In en, this message translates to:
  /// **'Approval requests'**
  String get embassySettingsNotifApprovalsLabel;

  /// No description provided for @embassySettingsNotifApprovalsDesc.
  ///
  /// In en, this message translates to:
  /// **'Reports, inbound jobs, agreement proposals, pairing requests, and tool links waiting for action.'**
  String get embassySettingsNotifApprovalsDesc;

  /// No description provided for @embassySettingsNotifRemindersLabel.
  ///
  /// In en, this message translates to:
  /// **'Approval reminders'**
  String get embassySettingsNotifRemindersLabel;

  /// No description provided for @embassySettingsNotifRemindersDesc.
  ///
  /// In en, this message translates to:
  /// **'24-hour and 72-hour reminders for pending report approvals.'**
  String get embassySettingsNotifRemindersDesc;

  /// No description provided for @embassySettingsNotifDeliveriesLabel.
  ///
  /// In en, this message translates to:
  /// **'Runs and deliveries'**
  String get embassySettingsNotifDeliveriesLabel;

  /// No description provided for @embassySettingsNotifDeliveriesDesc.
  ///
  /// In en, this message translates to:
  /// **'Failed runs, blocked or dead deliveries, and received reports.'**
  String get embassySettingsNotifDeliveriesDesc;

  /// No description provided for @embassySettingsNotifAgreementsLabel.
  ///
  /// In en, this message translates to:
  /// **'Agreements, peers, and links'**
  String get embassySettingsNotifAgreementsLabel;

  /// No description provided for @embassySettingsNotifAgreementsDesc.
  ///
  /// In en, this message translates to:
  /// **'Lifecycle updates for agreements, trusted peers, tool links, and remote jobs.'**
  String get embassySettingsNotifAgreementsDesc;

  /// No description provided for @embassySettingsNotifHealthLabel.
  ///
  /// In en, this message translates to:
  /// **'Health and integrity alerts'**
  String get embassySettingsNotifHealthLabel;

  /// No description provided for @embassySettingsNotifHealthDesc.
  ///
  /// In en, this message translates to:
  /// **'Node component outages and audit integrity alerts.'**
  String get embassySettingsNotifHealthDesc;

  /// No description provided for @embassySettingsNotifScopeNote.
  ///
  /// In en, this message translates to:
  /// **'Notifications appear in the panel and, if you turn it on, on your device. Email, Slack and webhook are not supported in this release.'**
  String get embassySettingsNotifScopeNote;

  /// No description provided for @embassyExternalTitle.
  ///
  /// In en, this message translates to:
  /// **'External MCP connections'**
  String get embassyExternalTitle;

  /// No description provided for @embassyExternalIntro.
  ///
  /// In en, this message translates to:
  /// **'Claude and Codex connect to this node with your permission. They can use only the records and tools you choose.'**
  String get embassyExternalIntro;

  /// No description provided for @embassyExternalHow.
  ///
  /// In en, this message translates to:
  /// **'HOW TO CONNECT'**
  String get embassyExternalHow;

  /// No description provided for @embassyExternalConnections.
  ///
  /// In en, this message translates to:
  /// **'CONNECTIONS'**
  String get embassyExternalConnections;

  /// No description provided for @embassyExternalDownloadTitle.
  ///
  /// In en, this message translates to:
  /// **'Download the connection program.'**
  String get embassyExternalDownloadTitle;

  /// No description provided for @embassyExternalDownloadBody.
  ///
  /// In en, this message translates to:
  /// **'Open the downloaded file once. The node stays off the internet.'**
  String get embassyExternalDownloadBody;

  /// No description provided for @embassyExternalDownloadAction.
  ///
  /// In en, this message translates to:
  /// **'Download for Windows'**
  String get embassyExternalDownloadAction;

  /// No description provided for @embassyExternalDownloadMissing.
  ///
  /// In en, this message translates to:
  /// **'This node has no download. Ask the person who set up the node for the program.'**
  String get embassyExternalDownloadMissing;

  /// No description provided for @embassyExternalDownloadFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not download the program. Try again.'**
  String get embassyExternalDownloadFailed;

  /// No description provided for @embassyExternalDownloadPhone.
  ///
  /// In en, this message translates to:
  /// **'Set this up on the computer that runs the node. Download the program there.'**
  String get embassyExternalDownloadPhone;

  /// No description provided for @embassyExternalCommandTitle.
  ///
  /// In en, this message translates to:
  /// **'Paste this command into PowerShell.'**
  String get embassyExternalCommandTitle;

  /// No description provided for @embassyExternalConfigTitle.
  ///
  /// In en, this message translates to:
  /// **'Add this to the settings file.'**
  String get embassyExternalConfigTitle;

  /// No description provided for @embassyExternalConfigBody.
  ///
  /// In en, this message translates to:
  /// **'Settings › Developer › Edit config.'**
  String get embassyExternalConfigBody;

  /// No description provided for @embassyExternalConfigUser.
  ///
  /// In en, this message translates to:
  /// **'user'**
  String get embassyExternalConfigUser;

  /// No description provided for @embassyExternalAskTitle.
  ///
  /// In en, this message translates to:
  /// **'Reopen the app and write this in the chat.'**
  String get embassyExternalAskTitle;

  /// No description provided for @embassyExternalAskText.
  ///
  /// In en, this message translates to:
  /// **'call the embassy_connect tool and show me the link and the code'**
  String get embassyExternalAskText;

  /// No description provided for @embassyExternalOpenTitle.
  ///
  /// In en, this message translates to:
  /// **'Open the link you get.'**
  String get embassyExternalOpenTitle;

  /// No description provided for @embassyExternalOpenBody.
  ///
  /// In en, this message translates to:
  /// **'Compare the code, choose permissions and sign with your wallet.'**
  String get embassyExternalOpenBody;

  /// No description provided for @embassyExternalCopy.
  ///
  /// In en, this message translates to:
  /// **'Copy'**
  String get embassyExternalCopy;

  /// No description provided for @embassyExternalEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No app connected yet'**
  String get embassyExternalEmptyTitle;

  /// No description provided for @embassyExternalEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'The app appears here once you finish the steps and sign. You can change its permissions or revoke its access here.'**
  String get embassyExternalEmptyBody;

  /// No description provided for @embassyExternalRule.
  ///
  /// In en, this message translates to:
  /// **'Access stays open for up to 8 hours. Pairing is remembered for 30 days.'**
  String get embassyExternalRule;

  /// No description provided for @embassyExternalOptions.
  ///
  /// In en, this message translates to:
  /// **'{client} options'**
  String embassyExternalOptions(String client);

  /// No description provided for @embassyExternalManage.
  ///
  /// In en, this message translates to:
  /// **'Manage permissions'**
  String get embassyExternalManage;

  /// No description provided for @embassyExternalRevoke.
  ///
  /// In en, this message translates to:
  /// **'Revoke access'**
  String get embassyExternalRevoke;

  /// No description provided for @embassyExternalRevokeAsk.
  ///
  /// In en, this message translates to:
  /// **'Revoke access for {client}?'**
  String embassyExternalRevokeAsk(String client);

  /// No description provided for @embassyExternalRevokeBody.
  ///
  /// In en, this message translates to:
  /// **'The app can no longer use this node. To connect it again you pair it from the start.'**
  String get embassyExternalRevokeBody;

  /// No description provided for @embassyExternalSumRead.
  ///
  /// In en, this message translates to:
  /// **'Reading'**
  String get embassyExternalSumRead;

  /// No description provided for @embassyExternalSumWrite.
  ///
  /// In en, this message translates to:
  /// **'managing operations'**
  String get embassyExternalSumWrite;

  /// No description provided for @embassyExternalSumReports.
  ///
  /// In en, this message translates to:
  /// **'report contents'**
  String get embassyExternalSumReports;

  /// No description provided for @embassyExternalSumTools.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{1 organization tool} other{{count} organization tools}}'**
  String embassyExternalSumTools(int count);

  /// No description provided for @embassyExternalSumAnd.
  ///
  /// In en, this message translates to:
  /// **'{first} and {last}'**
  String embassyExternalSumAnd(String first, String last);

  /// No description provided for @embassyExternalSumNone.
  ///
  /// In en, this message translates to:
  /// **'No permissions'**
  String get embassyExternalSumNone;

  /// No description provided for @embassyExternalUsedNever.
  ///
  /// In en, this message translates to:
  /// **'Not used yet.'**
  String get embassyExternalUsedNever;

  /// No description provided for @embassyExternalUsedNow.
  ///
  /// In en, this message translates to:
  /// **'Used just now.'**
  String get embassyExternalUsedNow;

  /// No description provided for @embassyExternalUsed.
  ///
  /// In en, this message translates to:
  /// **'Used {time} ago.'**
  String embassyExternalUsed(String time);

  /// No description provided for @embassyExternalOpenFor.
  ///
  /// In en, this message translates to:
  /// **'Access stays open for another {time}.'**
  String embassyExternalOpenFor(String time);

  /// No description provided for @embassyExternalExpired.
  ///
  /// In en, this message translates to:
  /// **'Access has expired. To renew it, call embassy_connect in the chat.'**
  String get embassyExternalExpired;

  /// No description provided for @embassyExternalDays.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{1 day} other{{count} days}}'**
  String embassyExternalDays(int count);

  /// No description provided for @embassyExternalHours.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{1 hour} other{{count} hours}}'**
  String embassyExternalHours(int count);

  /// No description provided for @embassyExternalMinutes.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{1 minute} other{{count} minutes}}'**
  String embassyExternalMinutes(int count);

  /// No description provided for @embassyExternalPairTitle.
  ///
  /// In en, this message translates to:
  /// **'{client} wants to connect'**
  String embassyExternalPairTitle(String client);

  /// No description provided for @embassyExternalPairIntro.
  ///
  /// In en, this message translates to:
  /// **'The request came from this computer. Reject it if the code differs from the one in your chat.'**
  String get embassyExternalPairIntro;

  /// No description provided for @embassyExternalEditTitle.
  ///
  /// In en, this message translates to:
  /// **'{client} permissions'**
  String embassyExternalEditTitle(String client);

  /// No description provided for @embassyExternalEditIntro.
  ///
  /// In en, this message translates to:
  /// **'The new permissions apply once you sign. Access is renewed for up to 8 hours.'**
  String get embassyExternalEditIntro;

  /// No description provided for @embassyExternalCode.
  ///
  /// In en, this message translates to:
  /// **'CODE'**
  String get embassyExternalCode;

  /// No description provided for @embassyExternalCodeBody.
  ///
  /// In en, this message translates to:
  /// **'Compare it with the code in your chat. The code is valid for another {time}.'**
  String embassyExternalCodeBody(String time);

  /// No description provided for @embassyExternalState.
  ///
  /// In en, this message translates to:
  /// **'STATUS'**
  String get embassyExternalState;

  /// No description provided for @embassyExternalPrivacy.
  ///
  /// In en, this message translates to:
  /// **'{client, select, codex{What Codex reads goes to OpenAI’s servers.} desktop{What Claude Desktop reads goes to Claude’s servers.} other{What Claude Code reads goes to Claude’s servers.}} Signing costs nothing. Access stays open for up to 8 hours and you can revoke it at any time.'**
  String embassyExternalPrivacy(String client);

  /// No description provided for @embassyExternalCan.
  ///
  /// In en, this message translates to:
  /// **'WHAT MAY IT DO?'**
  String get embassyExternalCan;

  /// No description provided for @embassyExternalRead.
  ///
  /// In en, this message translates to:
  /// **'Read records'**
  String get embassyExternalRead;

  /// No description provided for @embassyExternalReadTag.
  ///
  /// In en, this message translates to:
  /// **'· recommended'**
  String get embassyExternalReadTag;

  /// No description provided for @embassyExternalReadBody.
  ///
  /// In en, this message translates to:
  /// **'Sees agreements, jobs, deliveries and audit records.'**
  String get embassyExternalReadBody;

  /// No description provided for @embassyExternalWrite.
  ///
  /// In en, this message translates to:
  /// **'Manage operations'**
  String get embassyExternalWrite;

  /// No description provided for @embassyExternalWriteBody.
  ///
  /// In en, this message translates to:
  /// **'Does most operations, such as starting a job, without asking you. Agreement and report decisions still wait for your approval in the panel.'**
  String get embassyExternalWriteBody;

  /// No description provided for @embassyExternalReports.
  ///
  /// In en, this message translates to:
  /// **'Report contents'**
  String get embassyExternalReports;

  /// No description provided for @embassyExternalReportsBody.
  ///
  /// In en, this message translates to:
  /// **'Reads the data inside reports.'**
  String get embassyExternalReportsBody;

  /// No description provided for @embassyExternalTools.
  ///
  /// In en, this message translates to:
  /// **'ORGANIZATION TOOLS'**
  String get embassyExternalTools;

  /// No description provided for @embassyExternalToolsNote.
  ///
  /// In en, this message translates to:
  /// **'The tools you choose run without asking you.'**
  String get embassyExternalToolsNote;

  /// No description provided for @embassyExternalToolStock.
  ///
  /// In en, this message translates to:
  /// **'Stock query'**
  String get embassyExternalToolStock;

  /// No description provided for @embassyExternalToolStockBody.
  ///
  /// In en, this message translates to:
  /// **'Returns the stock level of products.'**
  String get embassyExternalToolStockBody;

  /// No description provided for @embassyExternalToolLowStock.
  ///
  /// In en, this message translates to:
  /// **'Low stock'**
  String get embassyExternalToolLowStock;

  /// No description provided for @embassyExternalToolLowStockBody.
  ///
  /// In en, this message translates to:
  /// **'Lists the products that are running low.'**
  String get embassyExternalToolLowStockBody;

  /// No description provided for @embassyExternalToolShipments.
  ///
  /// In en, this message translates to:
  /// **'Shipments'**
  String get embassyExternalToolShipments;

  /// No description provided for @embassyExternalToolShipmentsBody.
  ///
  /// In en, this message translates to:
  /// **'Lists the shipments and their status.'**
  String get embassyExternalToolShipmentsBody;

  /// No description provided for @embassyExternalToolConsignees.
  ///
  /// In en, this message translates to:
  /// **'Consignees'**
  String get embassyExternalToolConsignees;

  /// No description provided for @embassyExternalToolConsigneesBody.
  ///
  /// In en, this message translates to:
  /// **'Lists the consignees of the shipments.'**
  String get embassyExternalToolConsigneesBody;

  /// No description provided for @embassyExternalSign.
  ///
  /// In en, this message translates to:
  /// **'Sign with wallet and connect'**
  String get embassyExternalSign;

  /// No description provided for @embassyExternalSignEdit.
  ///
  /// In en, this message translates to:
  /// **'Sign with wallet and save'**
  String get embassyExternalSignEdit;

  /// No description provided for @embassyExternalConnected.
  ///
  /// In en, this message translates to:
  /// **'{client} is connected'**
  String embassyExternalConnected(String client);

  /// No description provided for @embassyExternalConnectedBody.
  ///
  /// In en, this message translates to:
  /// **'Go back to the chat and ask your question.'**
  String get embassyExternalConnectedBody;

  /// No description provided for @embassyExternalDenied.
  ///
  /// In en, this message translates to:
  /// **'Request rejected'**
  String get embassyExternalDenied;

  /// No description provided for @embassyExternalDeniedBody.
  ///
  /// In en, this message translates to:
  /// **'The code no longer works. Nothing was connected.'**
  String get embassyExternalDeniedBody;

  /// No description provided for @embassyExternalSee.
  ///
  /// In en, this message translates to:
  /// **'See connections'**
  String get embassyExternalSee;

  /// No description provided for @embassyExternalLinkBad.
  ///
  /// In en, this message translates to:
  /// **'This link is no longer valid'**
  String get embassyExternalLinkBad;

  /// No description provided for @embassyExternalLinkBadBody.
  ///
  /// In en, this message translates to:
  /// **'It may have expired, been used, or belong to another wallet. Call embassy_connect in the chat again.'**
  String get embassyExternalLinkBadBody;

  /// No description provided for @embassyExternalReviewBadBody.
  ///
  /// In en, this message translates to:
  /// **'It may have expired or belong to another wallet. Ask the app in the chat for a new one.'**
  String get embassyExternalReviewBadBody;

  /// No description provided for @embassyExternalLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not load connections'**
  String get embassyExternalLoadFailed;

  /// No description provided for @embassyExternalLoadFailedBody.
  ///
  /// In en, this message translates to:
  /// **'The node did not answer. Try again.'**
  String get embassyExternalLoadFailedBody;

  /// No description provided for @embassyExternalFailed.
  ///
  /// In en, this message translates to:
  /// **'Not completed. Check your wallet, your role and the time left on the link.'**
  String get embassyExternalFailed;

  /// No description provided for @embassyExternalOff.
  ///
  /// In en, this message translates to:
  /// **'External MCP is off on this node'**
  String get embassyExternalOff;

  /// No description provided for @embassyExternalOffBody.
  ///
  /// In en, this message translates to:
  /// **'Claude and Codex cannot connect right now. The person who set up the node can turn it on from the server.'**
  String get embassyExternalOffBody;

  /// No description provided for @embassyExternalOffRemote.
  ///
  /// In en, this message translates to:
  /// **'Claude and Codex cannot connect to this node. It runs on a remote server and the connection program works only with a node on your own computer.'**
  String get embassyExternalOffRemote;

  /// No description provided for @embassyExternalOffSetting.
  ///
  /// In en, this message translates to:
  /// **'Add this line to the node’s settings file.'**
  String get embassyExternalOffSetting;

  /// No description provided for @embassyExternalOffRestart.
  ///
  /// In en, this message translates to:
  /// **'Restart the node.'**
  String get embassyExternalOffRestart;

  /// No description provided for @embassyExternalOffUnlock.
  ///
  /// In en, this message translates to:
  /// **'Unlock the vault again from the panel.'**
  String get embassyExternalOffUnlock;

  /// No description provided for @embassyExternalOffUnlockBody.
  ///
  /// In en, this message translates to:
  /// **'Restarting locks the vault.'**
  String get embassyExternalOffUnlockBody;

  /// No description provided for @embassyExternalCheckAgain.
  ///
  /// In en, this message translates to:
  /// **'Check again'**
  String get embassyExternalCheckAgain;

  /// No description provided for @embassyExternalReviewIntro.
  ///
  /// In en, this message translates to:
  /// **'{client} prepared this operation. Check the details before you continue.'**
  String embassyExternalReviewIntro(String client);

  /// No description provided for @embassyExternalReviewTime.
  ///
  /// In en, this message translates to:
  /// **'The request is valid for another {time}.'**
  String embassyExternalReviewTime(String time);

  /// No description provided for @embassyExternalReviewNote.
  ///
  /// In en, this message translates to:
  /// **'Nothing runs until you continue. Operations that need a signature also open your wallet.'**
  String get embassyExternalReviewNote;

  /// No description provided for @embassyExternalReviewDetails.
  ///
  /// In en, this message translates to:
  /// **'DETAILS'**
  String get embassyExternalReviewDetails;

  /// No description provided for @embassyExternalReviewNoDetails.
  ///
  /// In en, this message translates to:
  /// **'This operation has no extra details.'**
  String get embassyExternalReviewNoDetails;

  /// No description provided for @embassyExternalReviewContinue.
  ///
  /// In en, this message translates to:
  /// **'Review and continue'**
  String get embassyExternalReviewContinue;

  /// No description provided for @embassyExternalReviewPending.
  ///
  /// In en, this message translates to:
  /// **'Waiting for you'**
  String get embassyExternalReviewPending;

  /// No description provided for @embassyExternalReviewProcessing.
  ///
  /// In en, this message translates to:
  /// **'In progress'**
  String get embassyExternalReviewProcessing;

  /// No description provided for @embassyExternalReviewDone.
  ///
  /// In en, this message translates to:
  /// **'Done. You can go back to the chat.'**
  String get embassyExternalReviewDone;

  /// No description provided for @embassyExternalReviewClosed.
  ///
  /// In en, this message translates to:
  /// **'This request is closed. Ask for a new one in the chat.'**
  String get embassyExternalReviewClosed;

  /// No description provided for @gmPlanMode.
  ///
  /// In en, this message translates to:
  /// **'Plan'**
  String get gmPlanMode;

  /// No description provided for @gmWorkMode.
  ///
  /// In en, this message translates to:
  /// **'Work'**
  String get gmWorkMode;

  /// No description provided for @gmStartWork.
  ///
  /// In en, this message translates to:
  /// **'Start in Work'**
  String get gmStartWork;

  /// No description provided for @gmStop.
  ///
  /// In en, this message translates to:
  /// **'Stop'**
  String get gmStop;

  /// No description provided for @gmStepDone.
  ///
  /// In en, this message translates to:
  /// **'Done'**
  String get gmStepDone;

  /// No description provided for @gmStepRunning.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get gmStepRunning;

  /// No description provided for @gmStepWaiting.
  ///
  /// In en, this message translates to:
  /// **'Needs your approval'**
  String get gmStepWaiting;

  /// No description provided for @gmStepFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get gmStepFailed;

  /// No description provided for @gmStepQueued.
  ///
  /// In en, this message translates to:
  /// **'Up next'**
  String get gmStepQueued;

  /// No description provided for @gmStepTools.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 tool} other{{count} tools}}'**
  String gmStepTools(int count);

  /// No description provided for @gmStepSeconds.
  ///
  /// In en, this message translates to:
  /// **'{seconds} s'**
  String gmStepSeconds(int seconds);

  /// No description provided for @gmWorkProgress.
  ///
  /// In en, this message translates to:
  /// **'Step {step}'**
  String gmWorkProgress(int step);

  /// No description provided for @embassyWorkStart.
  ///
  /// In en, this message translates to:
  /// **'Start the plan'**
  String get embassyWorkStart;

  /// No description provided for @embassyWorkRunning.
  ///
  /// In en, this message translates to:
  /// **'The team is working on the plan. Nothing changes without your approval.'**
  String get embassyWorkRunning;

  /// No description provided for @embassyWorkWaiting.
  ///
  /// In en, this message translates to:
  /// **'Step {step} needs your approval before the team goes on.'**
  String embassyWorkWaiting(int step);

  /// No description provided for @embassyWorkDone.
  ///
  /// In en, this message translates to:
  /// **'Plan finished'**
  String get embassyWorkDone;

  /// No description provided for @embassyWorkStopped.
  ///
  /// In en, this message translates to:
  /// **'The work stopped at step {step}. Finished steps are saved, so the team can go on from there.'**
  String embassyWorkStopped(int step);

  /// No description provided for @embassyWorkContinue.
  ///
  /// In en, this message translates to:
  /// **'Continue'**
  String get embassyWorkContinue;

  /// No description provided for @embassyWorkRetry.
  ///
  /// In en, this message translates to:
  /// **'Try this step again'**
  String get embassyWorkRetry;

  /// No description provided for @embassyWorkBackToPlan.
  ///
  /// In en, this message translates to:
  /// **'Back to the plan'**
  String get embassyWorkBackToPlan;

  /// No description provided for @embassyWorkStepRunning.
  ///
  /// In en, this message translates to:
  /// **'The node\'s own model is working on this step. This can take a few minutes.'**
  String get embassyWorkStepRunning;

  /// No description provided for @embassyWorkApplied.
  ///
  /// In en, this message translates to:
  /// **'You approved this change.'**
  String get embassyWorkApplied;

  /// No description provided for @embassyWorkRejected.
  ///
  /// In en, this message translates to:
  /// **'You rejected this change.'**
  String get embassyWorkRejected;

  /// No description provided for @embassyWorkRead.
  ///
  /// In en, this message translates to:
  /// **'Read: {items}'**
  String embassyWorkRead(String items);

  /// No description provided for @embassyWorkStopFirst.
  ///
  /// In en, this message translates to:
  /// **'Stop the work to write a message'**
  String get embassyWorkStopFirst;

  /// No description provided for @embassyWorkAsk.
  ///
  /// In en, this message translates to:
  /// **'Ask the team something'**
  String get embassyWorkAsk;

  /// No description provided for @embassyEventDungeonMasterStep.
  ///
  /// In en, this message translates to:
  /// **'Dungeon Master ran a plan step'**
  String get embassyEventDungeonMasterStep;

  /// No description provided for @embassyEventDungeonMasterDecision.
  ///
  /// In en, this message translates to:
  /// **'A change Dungeon Master proposed was decided'**
  String get embassyEventDungeonMasterDecision;

  /// No description provided for @embassyActivityAgents.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 agent} other{{count} agents}}'**
  String embassyActivityAgents(int count);

  /// No description provided for @embassyActivityAgent.
  ///
  /// In en, this message translates to:
  /// **'{name} was called'**
  String embassyActivityAgent(String name);

  /// No description provided for @embassyActivityThinking.
  ///
  /// In en, this message translates to:
  /// **'Thinking'**
  String get embassyActivityThinking;

  /// No description provided for @embassyActivityThought.
  ///
  /// In en, this message translates to:
  /// **'Thought'**
  String get embassyActivityThought;

  /// No description provided for @embassyActivityReading.
  ///
  /// In en, this message translates to:
  /// **'Reading: {name}'**
  String embassyActivityReading(String name);

  /// No description provided for @embassyActivityRead.
  ///
  /// In en, this message translates to:
  /// **'Read: {name}'**
  String embassyActivityRead(String name);

  /// No description provided for @embassyActivityReadFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not read: {name}'**
  String embassyActivityReadFailed(String name);

  /// No description provided for @embassyActivityApproval.
  ///
  /// In en, this message translates to:
  /// **'Asked for approval: {name}'**
  String embassyActivityApproval(String name);

  /// No description provided for @embassyActivityHidden.
  ///
  /// In en, this message translates to:
  /// **'Not shown because it may contain a secret.'**
  String get embassyActivityHidden;

  /// No description provided for @embassyActivityNothing.
  ///
  /// In en, this message translates to:
  /// **'There was no record.'**
  String get embassyActivityNothing;

  /// No description provided for @embassyActivityTitle.
  ///
  /// In en, this message translates to:
  /// **'What the team did'**
  String get embassyActivityTitle;

  /// No description provided for @gmStepResult.
  ///
  /// In en, this message translates to:
  /// **'Result'**
  String get gmStepResult;

  /// No description provided for @embassyWorkUnchanged.
  ///
  /// In en, this message translates to:
  /// **'This step changed nothing on the node.'**
  String get embassyWorkUnchanged;
}

class _AppLocalizationsDelegate
    extends LocalizationsDelegate<AppLocalizations> {
  const _AppLocalizationsDelegate();

  @override
  Future<AppLocalizations> load(Locale locale) {
    return SynchronousFuture<AppLocalizations>(lookupAppLocalizations(locale));
  }

  @override
  bool isSupported(Locale locale) =>
      <String>['en', 'tr'].contains(locale.languageCode);

  @override
  bool shouldReload(_AppLocalizationsDelegate old) => false;
}

AppLocalizations lookupAppLocalizations(Locale locale) {
  // Lookup logic when only language code is specified.
  switch (locale.languageCode) {
    case 'en':
      return AppLocalizationsEn();
    case 'tr':
      return AppLocalizationsTr();
  }

  throw FlutterError(
      'AppLocalizations.delegate failed to load unsupported locale "$locale". This is likely '
      'an issue with the localizations generation tool. Please file an issue '
      'on GitHub with a reproducible sample app and the gen-l10n configuration '
      'that was used.');
}
