Feature: A measure whose target has no number

  A direction such as "trending down" cannot be met or missed.

  # @test:TestAMeasureWithNoNumericTargetIsNeitherMetNorBelow
  # @test:TestTheKPIPageSaysNoNumericTargetWhereThereIsNone
  Scenario: It is neither met nor below
    Given a measure whose target states no number
    When the KPI page is read
    Then it is marked as having no numeric target
    And it is not counted among the measures meeting their target

  # @test:TestEveryTargetWithNoNumberIsKnownAsOne
  # @test:TestMeasuresWithNoNumericTargetAreSortedApart
  # @test:TestTheKPIsToolSaysNoNumericTargetWhereThereIsNone
  Scenario: Everything that reads the verdict agrees
    Given the measures the console ships
    When the page is sorted by verdict and the agents' tool lists them
    Then those with no number stand apart from met and missed
    And every target without a digit is one of them
