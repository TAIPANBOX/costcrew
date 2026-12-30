Feature: A total that does not fit is refused

  Amounts are whole numbers of 64 bits. A total past that is refused by the
  read that makes it, and the page or the packet says so.

  # @test:TestTheRunsAndTheWarningsRefuseATotalPastSixtyFourBits
  # @test:TestTheOutcomeTablesRefuseATotalPastSixtyFourBits
  # @test:TestTheUnitsTotalsAreRefusedPastSixtyFourBits
  # @test:TestAnInvoiceAClosedMonthAndAnAnomalysSignalsRefuseWhatDoesNotFit
  # @test:TestASumTheStoreRefusesIsTheSameRefusal
  Scenario: Every monthly read refuses what it cannot add up
    Given a month whose amounts do not fit 64 bits together, with a credit that hides it
    When the month is read
    Then the read is refused and no wrapped figure is returned

  # @test:TestAMonthTooLargeToAddUpRefusesItsTableAndKeepsThePage
  # @test:TestAnAnomalysSignalsThatDoNotFitAreSaidToBeRefused
  Scenario: The page and the packet say so
    Given the same month
    When the AI pages and an analyst's packet are read
    Then the figure is refused with a sentence and the rest stays

  # @test:TestAModelsShareOfAVeryLargeRunIsNotWrapped
  Scenario: A share of a very large run
    Given a run of more than a trillion dollars on two models
    When its shares are read
    Then each is a share of the whole
