# language: en

Feature: The gateway's FOCUS 1.5 file gives the same figures as its default export

  TokenFuse can export one trace in two shapes. The FOCUS 1.5 one has a row
  for each kind of token a call was priced on, and keeps the cost in another
  column. Which of the two a person happened to export, or that they exported
  both, must not change a figure, and a file this console would have to guess
  at must not become one.

  # @test:TestTheSameTraceReadFromEitherShapeIsTheSame
  # @test:TestEveryPageShowsTheSameOfEitherShapeOfTheExport
  Scenario: Either file gives the same figures on every page
    Given one trace exported in both shapes
    When one console imports the default file and another the FOCUS 1.5 one
    Then both hold the same calls, tokens and amounts to the micro-dollar
    And every page and download shows the same

  # @test:TestTheSameTraceExportedBothWaysIsCountedOnce
  # @test:TestAnExportAddedLaterInTheOtherShapeAddsNothing
  Scenario: Both files of one period count its money once
    Given a folder with both files of one trace
    When it is imported three times, in either order of files
    Then each call is counted once, from the FOCUS 1.5 file

  # @test:TestAnyMixOfWindowsInBothShapesHoldsEachCallOnce
  Scenario: Overlapping periods in both shapes hold each call once
    Given exports of overlapping periods, some in one shape and some in the other
    When the folder is imported
    Then the total is what the calls in them cost, each once

  # @test:TestTwoStepsAlikeInEverythingElseAreTwoCallsAcrossFiles
  Scenario: Two calls alike but for their step stay two
    Given two calls of one run with the same second, model, tokens and cost
    When a period ends between them, so each is in its own file
    Then both are counted

  # @test:TestACallOfFiveKindRowsIsOneCallWithItsCostSummedOnce
  Scenario: A call on five rows is one call
    Given a call with uncached input, a cache read, two cache writes and output
    When its five rows are read
    Then it is one call, and its cost is their sum
    And what each kind of token cost is kept, and adds up to the call

  # @test:TestA15FileOfAnotherShapeIsRefusedWholeWithTheReason
  Scenario: A file of another shape is refused whole
    Given a file with a row missing, another cost source, an amount in BilledCost or a kind of token this console does not know
    When the folder is imported
    Then nothing of that file is stored
    And the import names the row and the reason

  # @test:TestARefused15FileLeavesTheDefaultOneCounted
  Scenario: A refused file takes nothing from the one beside it
    Given a default export and a FOCUS 1.5 file that is refused
    When the folder is imported
    Then the default export is counted as if it were alone

  # @test:TestACallRefusedInOneShapeIsRefusedInTheOther
  Scenario: A refused call is named with the money it carries
    Given a call whose unit begins like a formula
    When it is imported from either file
    Then the call is refused by its row and column
    And the import says how much money that leaves out

  # @test:TestTheMoneyOfARefusedCallIsSaidOnceAcrossFiles
  Scenario: A refused call in two files is named once
    Given a refused call that is in both shapes of the export, or in two windows of one
    When the folder is imported
    Then the call and its money are said once
    And two calls refused alike in one file are still two

  # @test:TestNoBillReaderTakesTheGateways15File
  Scenario: The gateway's file is not taken for a provider's bill
    Given the gateway's FOCUS 1.5 file in a cloud provider's folder
    When that provider's connector imports it
    Then it is refused, because it describes calls that provider bills itself

  # @test:TestNamesASpreadsheetWouldRunAreKeptWhole
  # @test:TestAMarkedCellIsReadBackAsItsValue
  Scenario: A name the gateway marked for spreadsheets is read as it was
    Given a model or a run whose name begins like a formula
    When the FOCUS 1.5 file is imported
    Then the name is kept without the mark the file carries

  # @test:TestAMarkOnANumberIsNotTakenOff
  Scenario: A mark on a number is not the gateway's
    Given a FOCUS 1.5 file whose step or token estimate begins with an apostrophe
    When it is imported
    Then that call is refused by its column

  # @test:TestTheImportSaysWhichCostA15FileCarries
  # @test:TestACheckOfBothShapesSaysThatItsTotalHoldsACallTwice
  Scenario: The import says what its total is made of
    Given a FOCUS 1.5 file
    When it is imported, or checked together with the default file
    Then the sentence names the column the total comes from
    And a check says that a call in two files is in its total twice

  # @test:TestADropOfThe15FileIsTheDropOfTheDefaultOne
  Scenario: The Cloudability drop is the same from either file
    Given a folder with the FOCUS 1.5 file, alone or beside the default one
    When the drop is built
    Then it is the drop of the default export

  # @test:TestCSVCellNeutralisesByColumnKind
  # @test:TestADownloadedUnitCannotStartAFormulaInTheMiddle
  Scenario: A download holds no formula after a separator
    Given a unit named with a semicolon and then an equals sign
    When a report is downloaded as CSV
    Then the part after the semicolon is text too
    And a reason of several lines, or with a plain list in it, is as it was typed
