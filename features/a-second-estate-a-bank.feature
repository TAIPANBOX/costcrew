# language: en

Feature: A second seeded estate, a bank's AI agents, chosen at start

  @decided 2026-12-13
  The console can be started on a second seeded estate, a bank with eleven
  business units, twelve teams and 235 AI agents, so a demo shows the same
  organisation the stack's other consoles are filled from. The default estate
  and everything measured on it stay as they are. Every figure the bank's
  pages show reconciles with the scenario it is built from: December AI spend
  per team is the sum of that team's agents, the closed months carry each
  unit's spend and the shared platform allocation, and the two agent-caused
  findings are found under their own names and attributed to the agents that
  caused them.

  @test:TestTheDefaultEstateIsTheSameBeforeAndAfterASwap
  Scenario: Choosing the bank leaves the default estate untouched
    Given the default estate, fingerprinted
    When the bank's estate is chosen and the default chosen back
    Then every generated row of the default estate is the same as before

  @test:TestMeridianEveryTeamsDecemberAISpendIsItsAgentsMonthToDate
  Scenario: A team's December AI spend is its agents' month to date
    Given the bank's estate
    When its AI desk's December rows are added up per team and per unit
    Then each team's total is the sum of its agents' month-to-date spend

  @test:TestMeridianClosedMonthsAreTheScenariosUnitSpend
  Scenario: The closed months carry each unit's spend and the shared platform
    Given the scenario's closed October and November
    When the AI desk's rows for those months are added up per unit
    Then each unit's spend is the scenario's to the cent and the shared AI
      platform is 6.2% of usage

  @test:TestMeridianCloudDesksAreSizedToTheScenario
  Scenario: The cloud desks are the bank's cloud bill
    Given the scenario's monthly cloud spend per provider
    When November is added up per desk
    Then each desk is within 0.1% of the scenario's figure

  @test:TestMeridianBudgetsAreTheScenarios
  Scenario: AI budgets and owners are the scenario's
    Given the bank's estate
    When the AI budgets are added up and the owners read
    Then the monthly AI budget is the scenario's and every team has its head
      as owner

  @test:TestMeridianWindowAndCrew
  Scenario: The bank's window and crew
    Given the bank's estate
    Then its history runs from October 2025 to the scenario's day and the
      crew carries the AI spend watcher and the FinOps routine agents

  @test:TestMeridianPlantedEventsAreScored
  Scenario: The detector finds what was planted and nothing it must ignore
    Given the bank's planted events, true and false
    When the detector runs over the generated estate
    Then every event that must be found is found on its day, in its direction,
      including the two agent-caused AI findings, and no announced driver is
      reported

  @test:TestMeridianPlantedFindingsKeepTheirNamesAndTheirAgents
  Scenario: The agent-caused findings keep the names the stack gives them
    Given the bank's estate, detected
    Then CC-A-1207 and CC-A-1205 are stored under those names, on their teams
      and days, each naming the agent that caused it

  @test:TestMeridianGatewayCallsAddUpToEveryAgentAndTheLedger
  Scenario: The gateway export is the ledger, run by run
    Given the bank's gateway export for December
    Then every agent's calls add up to its month to date, every team and
      provider adds up day by day to the AI desk's rows, the reference agent's
      runs are all there with the larger model inside the complex ones, and
      the incident runs end on the call the gateway refused

  @test:TestTheMeridianEstateIsBuiltAndHeldToTheScenario
  Scenario: The bank's console is built from an empty folder and held to the scenario
    Given the binary started with the bank's estate on an empty folder
    When its store is read back
    Then December AI charges per team are the agents' month to date, the
      closed months are frozen per unit, CC-A-1207 and CC-A-1205 are attributed
      to their agents and handled by the AI spend watcher, the queue holds
      fifteen to twenty findings with three to five open and a couple
      dismissed, each found the morning after its day and closed after that,
      the routines are on the board, and the same folder refuses to start
      under the default estate

  @test:TestBusinessOutcomesMakeCostPerOutcomeComputable
  Scenario: The units' business outcomes make the cost per outcome real
    Given the bank's estate with its units' outcome feed
    When the KPIs and the maturity ladder are read for December
    Then each unit's AI cost per outcome is the scenario's beside the cost of
      the same work by people, the cost-per-outcome KPI reports a number, and
      unit economics stands at walk
