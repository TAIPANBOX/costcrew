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

  # @test:TestACostPerOutcomeTooLargeToHoldIsRefused
  Scenario: A cost per outcome that does not fit
    Given a units' outcome feed and AI charges whose cost per outcome does not fit 64 bits
    When the measures are read
    Then the figure is refused with the reason

  # @test:TestMicrosAtTheEndOfSixtyFourBitsRoundWithoutWrapping
  Scenario: An amount at the very end of 64 bits
    Given an amount the console can just hold
    When it is rounded to cents and printed
    Then it keeps its sign and its size

  # @test:TestAChangeOfPriceOnAVeryLargeDayIsStillNamed
  # @test:TestAVeryLargeRiseInPriceKeepsItsSize
  Scenario: A change of price on a very large day
    Given a day of six quadrillion tokens at another price than the days before
    When the anomaly's signals are read
    Then the change of price is named with its true size
