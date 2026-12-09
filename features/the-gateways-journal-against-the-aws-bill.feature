# language: en

Feature: The gateway's journal set beside the AWS bill

  Asked for in the plan of 2026-12-09 for the agent runs through AWS and
  Bedrock: the console reads the gateway's export from every door, a third
  door for Bedrock included, reads the AWS bill in its CUR 2.0 form with the
  caller's identity and session tags, and reconciles the two per agent, door,
  model and region: what the journal recorded, what AWS billed, the difference,
  and how far the bill lags the journal. On the bill's side the agent comes
  from the session tag, or from the caller's role when there is no tag. The
  question it answers: which agent spent the money, when the cloud's own
  budgets react hours later.

  # @test:TestTheBedrockDoorsFolderIsReadAsTheBedrockDoors
  Scenario: The Bedrock door's export is read as that door's
    Given the main gateway's export, the OpenAI-wire door's and the Bedrock door's, each in its own folder
    When the connector imports the three folders
    Then every row is named by the door whose folder it came from
    And the import counts the rows through each door

  # @test:TestTheBedrockFolderMayNotBeAnotherDoorsFolder
  Scenario: One folder set as two doors is refused
    Given the Bedrock door's folder is the main folder or the OpenAI-wire door's folder
    When the connector imports
    Then nothing is imported and the refusal names the Bedrock door's folder

  # @test:TestTheLauncherSetsTheBedrockDoorsFolder
  Scenario: A launcher sets the Bedrock door's folder on the command line
    Given a launcher passes -focus-dir and -focus-dir-bedrock
    When the console starts
    Then the Bedrock door's folder is saved on the connector
    And a Bedrock folder with no main folder, or the same as the main folder, stops the start

  # @test:TestTheAWSBillIsSetBesideTheGatewaysJournalByAgentDoorModelAndRegion
  Scenario: The journal and the bill side by side per agent, door, model and region
    Given the Bedrock door's journal and a CUR 2.0 bill for the same day
    When the reconciliation is built
    Then each agent, model and region shows the journal's sum, the bill's sum and the difference
    And it names the doors the journal's calls went through
    And an agent tagged by its session is found by the tag, and one with no tag by its role
    And money the bill holds that no door recorded is a row of its own
    And a credit is kept apart from usage

  # @test:TestAGatewayCallTheBillHasNotReachedIsNotBilledYetWithItsLag
  Scenario: The bill lags the journal and the page says by how much
    Given a call the journal recorded after the last hour the bill covers
    When the reconciliation is built
    Then that row is not billed yet
    And it says how many hours the journal is ahead of the bill

  # @test:TestOnlyTheDoorsThatReachAWSAreReconciled
  Scenario: Only the doors that reach AWS are set beside the AWS bill
    Given calls through the main gateway and through the Bedrock door
    When the reconciliation is built with the default doors
    Then only the Bedrock door's calls are on the journal's side
    And a door with no region stated is not matched to the bill's region by a guess

  # @test:TestAModelTheBillNamesOnlyByItsUsageTypeIsMappedOrKeptApart
  Scenario: A model the bill names only by its usage type
    Given a bill row with no model in its resource id
    When the reconciliation is built
    Then the row keeps the usage type as its model and stands apart
    And once a model map names the gateway's model the two are matched

  # @test:TestTheBillFolderIsTheBillAndAReimportConverges
  Scenario: The bill folder is the bill
    Given a bill already imported
    When the same folder is imported again, and then AWS replaces the month's file
    Then a second import changes nothing, and the store follows the replaced file

  # @test:TestARefusedBillKeepsTheBillAlreadyRead
  Scenario: A refused bill leaves the earlier bill standing
    Given a bill already imported
    When a file with a row in another currency arrives
    Then the import is refused naming the currency and the file
    And the earlier bill is unchanged

  # @test:TestHostileBillsAreRefusedByName
  Scenario: A hostile bill is refused by name
    Given a bill with a missing column, a cost that is not a number or is past a billion, tags that are not JSON, an agent tag with a control character or a formula, a bad time, an end before its start, or a ragged row
    When the connector imports it
    Then the import is refused naming what was wrong and nothing is stored

  # @test:TestALinkOrAParquetFileInTheBillFolderIsNamedNotRead
  Scenario: A link or a Parquet file in the bill folder is named and not read
    Given a bill folder holding a Parquet file and a link to a file outside it
    When the connector imports
    Then neither is read and the sentence names them

  # @test:TestTheBillsDryRunWritesNothing
  Scenario: Testing the bill connector writes nothing
    Given a bill folder
    When the connector is tested
    Then it says what it would read and stores nothing

  # @test:TestTheBillsSettingsAreReadStrictly
  Scenario: A bad setting is refused
    Given an unknown door, a region that is not a region name, a role or model map with an empty side, or a tolerance in words
    When the connector imports
    Then the import is refused

  # @test:TestAnUnreadBillReconcilesAsNotBilledYet
  Scenario: Before any bill is read the journal is not billed yet
    Given the journal and no bill
    When the reconciliation is built
    Then every journal row is not billed yet

  # @test:TestTheAWSReconciliationPageShowsTheJournalBesideTheBill
  Scenario: The page shows the journal beside the bill
    Given the journal and a bill in the console's store
    When a person opens the AWS reconciliation page
    Then it shows each agent with its doors, model, region, journal, bill, gap, status and lag
    And an agent tag carrying markup is shown as text

  # @test:TestTheAWSReconciliationCSVKeepsAFormulaAsText
  Scenario: The CSV carries every row and the total, and no formula
    Given the journal and a bill
    When a person downloads the AWS reconciliation as CSV
    Then it carries every row and a total line, and a value that opens as a formula is text

  # @test:TestTheAWSReconciliationBeforeAnyImportSaysSo
  Scenario: Before any import the page says there is nothing to reconcile
    Given a fresh console
    When a person opens the AWS reconciliation page
    Then it says there is nothing to reconcile, and the provider reconciliation leads to it

  # @test:TestAViewerReadsTheAWSReconciliation
  Scenario: A viewer reads the AWS reconciliation
    Given a viewer
    When the viewer opens the page and the CSV
    Then both are served

  # @test:TestABillsMonthlyLineDoesNotStretchItsCoverage
  Scenario: A monthly line does not stretch what the bill covers
    Given a bill with a Tax line that runs to the end of the month
    When the reconciliation is built
    Then the bill covers through the last hour of its usage, not the month's end
    And a call after that hour is not billed yet, with its lag

  # @test:TestCallsTheBillHasNotReachedAreKeptApartFromTheBilledPart
  Scenario: Calls the bill has not reached are kept out of the gap
    Given an agent whose calls of yesterday are in the bill and whose calls of today are not
    When the reconciliation is built
    Then today's calls are shown as not in the bill yet
    And the gap and the status compare the bill with yesterday's calls alone

  # @test:TestTheSameBillLineInTwoFilesIsRefused
  Scenario: Two deliveries of one period are refused, not counted twice
    Given two export runs of the same month in the bill folder
    When the connector imports
    Then the import is refused naming both files

  # @test:TestDiscountedUsageIsUsage
  Scenario: Discounted usage is usage
    Given a bill line of discounted usage
    When the reconciliation is built
    Then it is read as usage an agent made

  # @test:TestADoorWithNoRegionDoesNotMatchABillRowWithNoRegion
  Scenario: A door with no region never matches a bill row with no region
    Given a door with no region stated and bill rows with no region
    When the reconciliation is built
    Then the journal and the bill stay on separate rows
