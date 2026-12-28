// SPDX-License-Identifier: GPL-2.0-or-later
package main

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

//go:embed payload/*
var content embed.FS

type asset struct{ source, path string }

var assets = []asset{
	{"voice/sounds/voice/ko/barko/Advisor/PowerShield.wav", "sounds/voice/ko/barko/Advisor/PowerShield.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/PowerLow.wav", "sounds/voice/ko/barko/Advisor/PowerLow.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/PowerFactory.wav", "sounds/voice/ko/barko/Advisor/PowerFactory.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/PowerDrop.wav", "sounds/voice/ko/barko/Advisor/PowerDrop.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/PowerDrain.wav", "sounds/voice/ko/barko/Advisor/PowerDrain.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/PowerConversion.wav", "sounds/voice/ko/barko/Advisor/PowerConversion.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/PowerCloak.wav", "sounds/voice/ko/barko/Advisor/PowerCloak.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/PowerBuilders.wav", "sounds/voice/ko/barko/Advisor/PowerBuilders.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/MetalLow.wav", "sounds/voice/ko/barko/Advisor/MetalLow.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/MetalFactory.wav", "sounds/voice/ko/barko/Advisor/MetalFactory.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/MetalDrop.wav", "sounds/voice/ko/barko/Advisor/MetalDrop.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/MetalDrain.wav", "sounds/voice/ko/barko/Advisor/MetalDrain.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/MetalBuilders.wav", "sounds/voice/ko/barko/Advisor/MetalBuilders.wav"},
	{"GPL-2.0-or-later.txt", "LuaMenu/Config/BAR-KO/GPL-2.0-or-later.txt"},
	{"Pretendard-OFL.txt", "LuaMenu/Config/BAR-KO/Pretendard-OFL.txt"},
	{"HangulTactics-Medium.ttf", "fonts/exo2/zz_bar_ko_tactics_medium.ttf"},
	{"Pretendard-SemiBold.ttf", "fonts/exo2/zz_bar_ko_pretendard_semibold.ttf"},
	{"korean.json", "language/en/zz_bar_ko.json"},
	{"lobby.json", "LuaMenu/Config/BAR-KO/lobby.json"},
	{"display.json", "LuaMenu/Config/BAR-KO/display.json"},
	{"stringUtilities.lua", "LuaMenu/widgets/chobby/utilities/stringUtilities.lua"},
	{"scavengers.txt", "gamedata/scavengers/infotext.txt"},
	{"units.json", "language/en/zz_bar_ko_units.json"},
	{"", "LuaUI/Widgets/gui_bar_ko_resources.lua"},
	{"interface.json", "language/en/interface.json"},
	{"gui_bar_ko_widgets.lua", "LuaUI/Widgets/gui_bar_ko_widgets.lua"},
	{"", "fonts/exo2/zz_bar_ko_NanumGothic.ttf"},
	{"", "LuaMenu/Config/BAR-KO/NanumGothic-OFL.txt"},
	{"voice/LuaUI/Widgets/gui_bar_ko_advisor.lua", "LuaUI/Widgets/gui_bar_ko_advisor.lua"},
	{"voice/LuaUI/Widgets/gui_bar_ko_options.lua", "LuaUI/Widgets/gui_bar_ko_options.lua"},
	{"voice/sounds/voice/ko/barko/Advisor/Bomber.wav", "sounds/voice/ko/barko/Advisor/Bomber.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/Build120.wav", "sounds/voice/ko/barko/Advisor/Build120.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/Build30.wav", "sounds/voice/ko/barko/Advisor/Build30.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/Build60.wav", "sounds/voice/ko/barko/Advisor/Build60.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/BuildMetal.wav", "sounds/voice/ko/barko/Advisor/BuildMetal.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/BuildPower.wav", "sounds/voice/ko/barko/Advisor/BuildPower.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/BuildSlow.wav", "sounds/voice/ko/barko/Advisor/BuildSlow.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/Metal.wav", "sounds/voice/ko/barko/Advisor/Metal.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/Power.wav", "sounds/voice/ko/barko/Advisor/Power.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/Power10.wav", "sounds/voice/ko/barko/Advisor/Power10.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/Power15.wav", "sounds/voice/ko/barko/Advisor/Power15.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/Shield.wav", "sounds/voice/ko/barko/Advisor/Shield.wav"},
	{"voice/sounds/voice/ko/barko/Advisor/ShieldPower.wav", "sounds/voice/ko/barko/Advisor/ShieldPower.wav"},
	{"voice/LuaUI/Widgets/gui_bar_ko_captions.lua", "LuaUI/Widgets/gui_bar_ko_captions.lua"},
	{"voice/LuaUI/Widgets/snd_bar_ko_events.lua", "LuaUI/Widgets/snd_bar_ko_events.lua"},
	{"voice/LuaUI/Widgets/snd_bar_ko_missions.lua", "LuaUI/Widgets/snd_bar_ko_missions.lua"},
	{"voice/LuaUI/Widgets/snd_bar_ko_replies.lua", "LuaUI/Widgets/snd_bar_ko_replies.lua"},
	{"voice/sounds/voice/ko/barko/AdvancedRadarLost.wav", "sounds/voice/ko/barko/AdvancedRadarLost.wav"},
	{"voice/sounds/voice/ko/barko/AlliedNukeLaunched.wav", "sounds/voice/ko/barko/AlliedNukeLaunched.wav"},
	{"voice/sounds/voice/ko/barko/AllyRequestEnergy.wav", "sounds/voice/ko/barko/AllyRequestEnergy.wav"},
	{"voice/sounds/voice/ko/barko/AllyRequestMetal.wav", "sounds/voice/ko/barko/AllyRequestMetal.wav"},
	{"voice/sounds/voice/ko/barko/BattleDefeat.wav", "sounds/voice/ko/barko/BattleDefeat.wav"},
	{"voice/sounds/voice/ko/barko/BattleEnded.wav", "sounds/voice/ko/barko/BattleEnded.wav"},
	{"voice/sounds/voice/ko/barko/BattleVictory.wav", "sounds/voice/ko/barko/BattleVictory.wav"},
	{"voice/sounds/voice/ko/barko/ChooseStartLoc.wav", "sounds/voice/ko/barko/ChooseStartLoc.wav"},
	{"voice/sounds/voice/ko/barko/ComHeavyDamage.wav", "sounds/voice/ko/barko/ComHeavyDamage.wav"},
	{"voice/sounds/voice/ko/barko/CommanderUnderAttack.wav", "sounds/voice/ko/barko/CommanderUnderAttack.wav"},
	{"voice/sounds/voice/ko/barko/DefenseUnderAttack.wav", "sounds/voice/ko/barko/DefenseUnderAttack.wav"},
	{"voice/sounds/voice/ko/barko/Dominion/EliminationDanger.wav", "sounds/voice/ko/barko/Dominion/EliminationDanger.wav"},
	{"voice/sounds/voice/ko/barko/Dominion/EnemyTeamEliminated.wav", "sounds/voice/ko/barko/Dominion/EnemyTeamEliminated.wav"},
	{"voice/sounds/voice/ko/barko/Dominion/GainedLead.wav", "sounds/voice/ko/barko/Dominion/GainedLead.wav"},
	{"voice/sounds/voice/ko/barko/Dominion/LostLead.wav", "sounds/voice/ko/barko/Dominion/LostLead.wav"},
	{"voice/sounds/voice/ko/barko/Dominion/YourTeamEliminated.wav", "sounds/voice/ko/barko/Dominion/YourTeamEliminated.wav"},
	{"voice/sounds/voice/ko/barko/EconomyUnderAttack.wav", "sounds/voice/ko/barko/EconomyUnderAttack.wav"},
	{"voice/sounds/voice/ko/barko/EnemyCommanderDied.wav", "sounds/voice/ko/barko/EnemyCommanderDied.wav"},
	{"voice/sounds/voice/ko/barko/EnemyPlayerCaughtUp.wav", "sounds/voice/ko/barko/EnemyPlayerCaughtUp.wav"},
	{"voice/sounds/voice/ko/barko/EnemyPlayerDisconnected.wav", "sounds/voice/ko/barko/EnemyPlayerDisconnected.wav"},
	{"voice/sounds/voice/ko/barko/EnemyPlayerLagging.wav", "sounds/voice/ko/barko/EnemyPlayerLagging.wav"},
	{"voice/sounds/voice/ko/barko/EnemyPlayerReconnected.wav", "sounds/voice/ko/barko/EnemyPlayerReconnected.wav"},
	{"voice/sounds/voice/ko/barko/EnemyPlayerResigned.wav", "sounds/voice/ko/barko/EnemyPlayerResigned.wav"},
	{"voice/sounds/voice/ko/barko/EnemyPlayerTimedout.wav", "sounds/voice/ko/barko/EnemyPlayerTimedout.wav"},
	{"voice/sounds/voice/ko/barko/FactoryUnderAttack.wav", "sounds/voice/ko/barko/FactoryUnderAttack.wav"},
	{"voice/sounds/voice/ko/barko/FriendlyCommanderDied.wav", "sounds/voice/ko/barko/FriendlyCommanderDied.wav"},
	{"voice/sounds/voice/ko/barko/FriendlyCommanderSelfD.wav", "sounds/voice/ko/barko/FriendlyCommanderSelfD.wav"},
	{"voice/sounds/voice/ko/barko/GamePaused.wav", "sounds/voice/ko/barko/GamePaused.wav"},
	{"voice/sounds/voice/ko/barko/GameStarted.wav", "sounds/voice/ko/barko/GameStarted.wav"},
	{"voice/sounds/voice/ko/barko/GameUnpaused.wav", "sounds/voice/ko/barko/GameUnpaused.wav"},
	{"voice/sounds/voice/ko/barko/IdleConstructors.wav", "sounds/voice/ko/barko/IdleConstructors.wav"},
	{"voice/sounds/voice/ko/barko/LavaDropping.wav", "sounds/voice/ko/barko/LavaDropping.wav"},
	{"voice/sounds/voice/ko/barko/LavaRising.wav", "sounds/voice/ko/barko/LavaRising.wav"},
	{"voice/sounds/voice/ko/barko/LowMetal.wav", "sounds/voice/ko/barko/LowMetal.wav"},
	{"voice/sounds/voice/ko/barko/LowPower.wav", "sounds/voice/ko/barko/LowPower.wav"},
	{"voice/sounds/voice/ko/barko/LrpcTargetUnits.wav", "sounds/voice/ko/barko/LrpcTargetUnits.wav"},
	{"voice/sounds/voice/ko/barko/MaxUnitsReached.wav", "sounds/voice/ko/barko/MaxUnitsReached.wav"},
	{"voice/sounds/voice/ko/barko/MetalExtractorLost.wav", "sounds/voice/ko/barko/MetalExtractorLost.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc001.wav", "sounds/voice/ko/barko/Missions/sc001.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc003.wav", "sounds/voice/ko/barko/Missions/sc003.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc004.wav", "sounds/voice/ko/barko/Missions/sc004.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc005.wav", "sounds/voice/ko/barko/Missions/sc005.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc006.wav", "sounds/voice/ko/barko/Missions/sc006.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc007.wav", "sounds/voice/ko/barko/Missions/sc007.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc008.wav", "sounds/voice/ko/barko/Missions/sc008.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc009.wav", "sounds/voice/ko/barko/Missions/sc009.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc010.wav", "sounds/voice/ko/barko/Missions/sc010.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc011.wav", "sounds/voice/ko/barko/Missions/sc011.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc012.wav", "sounds/voice/ko/barko/Missions/sc012.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc013.wav", "sounds/voice/ko/barko/Missions/sc013.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc014.wav", "sounds/voice/ko/barko/Missions/sc014.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc015.wav", "sounds/voice/ko/barko/Missions/sc015.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc016.wav", "sounds/voice/ko/barko/Missions/sc016.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc017.wav", "sounds/voice/ko/barko/Missions/sc017.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc018.wav", "sounds/voice/ko/barko/Missions/sc018.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc019.wav", "sounds/voice/ko/barko/Missions/sc019.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc020.wav", "sounds/voice/ko/barko/Missions/sc020.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc021.wav", "sounds/voice/ko/barko/Missions/sc021.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc022.wav", "sounds/voice/ko/barko/Missions/sc022.wav"},
	{"voice/sounds/voice/ko/barko/Missions/sc022_failed.wav", "sounds/voice/ko/barko/Missions/sc022_failed.wav"},
	{"voice/sounds/voice/ko/barko/NeutralCommanderDied.wav", "sounds/voice/ko/barko/NeutralCommanderDied.wav"},
	{"voice/sounds/voice/ko/barko/NeutralCommanderSelfD.wav", "sounds/voice/ko/barko/NeutralCommanderSelfD.wav"},
	{"voice/sounds/voice/ko/barko/NeutralPlayerCaughtUp.wav", "sounds/voice/ko/barko/NeutralPlayerCaughtUp.wav"},
	{"voice/sounds/voice/ko/barko/NeutralPlayerDisconnected.wav", "sounds/voice/ko/barko/NeutralPlayerDisconnected.wav"},
	{"voice/sounds/voice/ko/barko/NeutralPlayerLagging.wav", "sounds/voice/ko/barko/NeutralPlayerLagging.wav"},
	{"voice/sounds/voice/ko/barko/NeutralPlayerReconnected.wav", "sounds/voice/ko/barko/NeutralPlayerReconnected.wav"},
	{"voice/sounds/voice/ko/barko/NeutralPlayerResigned.wav", "sounds/voice/ko/barko/NeutralPlayerResigned.wav"},
	{"voice/sounds/voice/ko/barko/NeutralPlayerTimedout.wav", "sounds/voice/ko/barko/NeutralPlayerTimedout.wav"},
	{"voice/sounds/voice/ko/barko/NukeLaunched.wav", "sounds/voice/ko/barko/NukeLaunched.wav"},
	{"voice/sounds/voice/ko/barko/PvE/AntiNukeReminder.wav", "sounds/voice/ko/barko/PvE/AntiNukeReminder.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Raptor_Queen10HealthLeft.wav", "sounds/voice/ko/barko/PvE/Raptor_Queen10HealthLeft.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Raptor_Queen25HealthLeft.wav", "sounds/voice/ko/barko/PvE/Raptor_Queen25HealthLeft.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Raptor_Queen50HealthLeft.wav", "sounds/voice/ko/barko/PvE/Raptor_Queen50HealthLeft.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Raptor_Queen50Ready.wav", "sounds/voice/ko/barko/PvE/Raptor_Queen50Ready.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Raptor_Queen5HealthLeft.wav", "sounds/voice/ko/barko/PvE/Raptor_Queen5HealthLeft.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Raptor_Queen75Ready.wav", "sounds/voice/ko/barko/PvE/Raptor_Queen75Ready.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Raptor_Queen90Ready.wav", "sounds/voice/ko/barko/PvE/Raptor_Queen90Ready.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Raptor_Queen95Ready.wav", "sounds/voice/ko/barko/PvE/Raptor_Queen95Ready.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Raptor_Queen98Ready.wav", "sounds/voice/ko/barko/PvE/Raptor_Queen98Ready.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Raptor_QueenGotStaggered.wav", "sounds/voice/ko/barko/PvE/Raptor_QueenGotStaggered.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Raptor_QueenIsDestroyed.wav", "sounds/voice/ko/barko/PvE/Raptor_QueenIsDestroyed.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Raptor_QueenIsReady.wav", "sounds/voice/ko/barko/PvE/Raptor_QueenIsReady.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Raptor_QueenNoLongerStaggered.wav", "sounds/voice/ko/barko/PvE/Raptor_QueenNoLongerStaggered.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Scav_Boss10HealthLeft.wav", "sounds/voice/ko/barko/PvE/Scav_Boss10HealthLeft.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Scav_Boss25HealthLeft.wav", "sounds/voice/ko/barko/PvE/Scav_Boss25HealthLeft.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Scav_Boss50HealthLeft.wav", "sounds/voice/ko/barko/PvE/Scav_Boss50HealthLeft.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Scav_Boss50Ready.wav", "sounds/voice/ko/barko/PvE/Scav_Boss50Ready.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Scav_Boss5HealthLeft.wav", "sounds/voice/ko/barko/PvE/Scav_Boss5HealthLeft.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Scav_Boss75Ready.wav", "sounds/voice/ko/barko/PvE/Scav_Boss75Ready.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Scav_Boss90Ready.wav", "sounds/voice/ko/barko/PvE/Scav_Boss90Ready.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Scav_Boss95Ready.wav", "sounds/voice/ko/barko/PvE/Scav_Boss95Ready.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Scav_Boss98Ready.wav", "sounds/voice/ko/barko/PvE/Scav_Boss98Ready.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Scav_BossGotStaggered.wav", "sounds/voice/ko/barko/PvE/Scav_BossGotStaggered.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Scav_BossIsDestroyed.wav", "sounds/voice/ko/barko/PvE/Scav_BossIsDestroyed.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Scav_BossIsReady.wav", "sounds/voice/ko/barko/PvE/Scav_BossIsReady.wav"},
	{"voice/sounds/voice/ko/barko/PvE/Scav_BossNoLongerStaggered.wav", "sounds/voice/ko/barko/PvE/Scav_BossNoLongerStaggered.wav"},
	{"voice/sounds/voice/ko/barko/RadarLost.wav", "sounds/voice/ko/barko/RadarLost.wav"},
	{"voice/sounds/voice/ko/barko/RaptorsAndScavsMixed.wav", "sounds/voice/ko/barko/RaptorsAndScavsMixed.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Acknowledge.wav", "sounds/voice/ko/barko/Replies/Acknowledge.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Activate.wav", "sounds/voice/ko/barko/Replies/Activate.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Assist.wav", "sounds/voice/ko/barko/Replies/Assist.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Attack.wav", "sounds/voice/ko/barko/Replies/Attack.wav"},
	{"voice/sounds/voice/ko/barko/Replies/AttackAlt.wav", "sounds/voice/ko/barko/Replies/AttackAlt.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Build.wav", "sounds/voice/ko/barko/Replies/Build.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Capture.wav", "sounds/voice/ko/barko/Replies/Capture.wav"},
	{"voice/sounds/voice/ko/barko/Replies/ClearTarget.wav", "sounds/voice/ko/barko/Replies/ClearTarget.wav"},
	{"voice/sounds/voice/ko/barko/Replies/CloakOff.wav", "sounds/voice/ko/barko/Replies/CloakOff.wav"},
	{"voice/sounds/voice/ko/barko/Replies/CloakOn.wav", "sounds/voice/ko/barko/Replies/CloakOn.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Deactivate.wav", "sounds/voice/ko/barko/Replies/Deactivate.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Disintegrator.wav", "sounds/voice/ko/barko/Replies/Disintegrator.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Fight.wav", "sounds/voice/ko/barko/Replies/Fight.wav"},
	{"voice/sounds/voice/ko/barko/Replies/FightSupport.wav", "sounds/voice/ko/barko/Replies/FightSupport.wav"},
	{"voice/sounds/voice/ko/barko/Replies/FireAtWill.wav", "sounds/voice/ko/barko/Replies/FireAtWill.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Guard.wav", "sounds/voice/ko/barko/Replies/Guard.wav"},
	{"voice/sounds/voice/ko/barko/Replies/HoldFire.wav", "sounds/voice/ko/barko/Replies/HoldFire.wav"},
	{"voice/sounds/voice/ko/barko/Replies/HoldPosition.wav", "sounds/voice/ko/barko/Replies/HoldPosition.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Load.wav", "sounds/voice/ko/barko/Replies/Load.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Maneuver.wav", "sounds/voice/ko/barko/Replies/Maneuver.wav"},
	{"voice/sounds/voice/ko/barko/Replies/ManualFire.wav", "sounds/voice/ko/barko/Replies/ManualFire.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Move.wav", "sounds/voice/ko/barko/Replies/Move.wav"},
	{"voice/sounds/voice/ko/barko/Replies/MoveAlt.wav", "sounds/voice/ko/barko/Replies/MoveAlt.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Patrol.wav", "sounds/voice/ko/barko/Replies/Patrol.wav"},
	{"voice/sounds/voice/ko/barko/Replies/PriorityTarget.wav", "sounds/voice/ko/barko/Replies/PriorityTarget.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Produce.wav", "sounds/voice/ko/barko/Replies/Produce.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Reclaim.wav", "sounds/voice/ko/barko/Replies/Reclaim.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Repair.wav", "sounds/voice/ko/barko/Replies/Repair.wav"},
	{"voice/sounds/voice/ko/barko/Replies/RepeatOff.wav", "sounds/voice/ko/barko/Replies/RepeatOff.wav"},
	{"voice/sounds/voice/ko/barko/Replies/RepeatOn.wav", "sounds/voice/ko/barko/Replies/RepeatOn.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Resurrect.wav", "sounds/voice/ko/barko/Replies/Resurrect.wav"},
	{"voice/sounds/voice/ko/barko/Replies/ReturnFire.wav", "sounds/voice/ko/barko/Replies/ReturnFire.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Roam.wav", "sounds/voice/ko/barko/Replies/Roam.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Select.wav", "sounds/voice/ko/barko/Replies/Select.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectAir.wav", "sounds/voice/ko/barko/Replies/SelectAir.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectAlt.wav", "sounds/voice/ko/barko/Replies/SelectAlt.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectAntiAir.wav", "sounds/voice/ko/barko/Replies/SelectAntiAir.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectArtillery.wav", "sounds/voice/ko/barko/Replies/SelectArtillery.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectBot.wav", "sounds/voice/ko/barko/Replies/SelectBot.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectBuilder.wav", "sounds/voice/ko/barko/Replies/SelectBuilder.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectBuilding.wav", "sounds/voice/ko/barko/Replies/SelectBuilding.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectCommander.wav", "sounds/voice/ko/barko/Replies/SelectCommander.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectDefense.wav", "sounds/voice/ko/barko/Replies/SelectDefense.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectExtractor.wav", "sounds/voice/ko/barko/Replies/SelectExtractor.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectFactory.wav", "sounds/voice/ko/barko/Replies/SelectFactory.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectGroup.wav", "sounds/voice/ko/barko/Replies/SelectGroup.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectHover.wav", "sounds/voice/ko/barko/Replies/SelectHover.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectPower.wav", "sounds/voice/ko/barko/Replies/SelectPower.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectRadar.wav", "sounds/voice/ko/barko/Replies/SelectRadar.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectScout.wav", "sounds/voice/ko/barko/Replies/SelectScout.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectShip.wav", "sounds/voice/ko/barko/Replies/SelectShip.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectSonar.wav", "sounds/voice/ko/barko/Replies/SelectSonar.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectSub.wav", "sounds/voice/ko/barko/Replies/SelectSub.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectTransport.wav", "sounds/voice/ko/barko/Replies/SelectTransport.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelectVehicle.wav", "sounds/voice/ko/barko/Replies/SelectVehicle.wav"},
	{"voice/sounds/voice/ko/barko/Replies/SelfDestruct.wav", "sounds/voice/ko/barko/Replies/SelfDestruct.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Stockpile.wav", "sounds/voice/ko/barko/Replies/Stockpile.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Stop.wav", "sounds/voice/ko/barko/Replies/Stop.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Unload.wav", "sounds/voice/ko/barko/Replies/Unload.wav"},
	{"voice/sounds/voice/ko/barko/Replies/Wait.wav", "sounds/voice/ko/barko/Replies/Wait.wav"},
	{"voice/sounds/voice/ko/barko/RespawningCommanders/AlliedCommanderTransposed.wav", "sounds/voice/ko/barko/RespawningCommanders/AlliedCommanderTransposed.wav"},
	{"voice/sounds/voice/ko/barko/RespawningCommanders/CommanderEffigyLost.wav", "sounds/voice/ko/barko/RespawningCommanders/CommanderEffigyLost.wav"},
	{"voice/sounds/voice/ko/barko/RespawningCommanders/CommanderTransposed.wav", "sounds/voice/ko/barko/RespawningCommanders/CommanderTransposed.wav"},
	{"voice/sounds/voice/ko/barko/RespawningCommanders/EnemyCommanderTransposed.wav", "sounds/voice/ko/barko/RespawningCommanders/EnemyCommanderTransposed.wav"},
	{"voice/sounds/voice/ko/barko/TeamDownLastCommander.wav", "sounds/voice/ko/barko/TeamDownLastCommander.wav"},
	{"voice/sounds/voice/ko/barko/TeammateCaughtUp.wav", "sounds/voice/ko/barko/TeammateCaughtUp.wav"},
	{"voice/sounds/voice/ko/barko/TeammateDisconnected.wav", "sounds/voice/ko/barko/TeammateDisconnected.wav"},
	{"voice/sounds/voice/ko/barko/TeammateLagging.wav", "sounds/voice/ko/barko/TeammateLagging.wav"},
	{"voice/sounds/voice/ko/barko/TeammateReconnected.wav", "sounds/voice/ko/barko/TeammateReconnected.wav"},
	{"voice/sounds/voice/ko/barko/TeammateResigned.wav", "sounds/voice/ko/barko/TeammateResigned.wav"},
	{"voice/sounds/voice/ko/barko/TeammateTimedout.wav", "sounds/voice/ko/barko/TeammateTimedout.wav"},
	{"voice/sounds/voice/ko/barko/Tech2TeamReached.wav", "sounds/voice/ko/barko/Tech2TeamReached.wav"},
	{"voice/sounds/voice/ko/barko/Tech3TeamReached.wav", "sounds/voice/ko/barko/Tech3TeamReached.wav"},
	{"voice/sounds/voice/ko/barko/Tech4TeamReached.wav", "sounds/voice/ko/barko/Tech4TeamReached.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/AirTransportDetected.wav", "sounds/voice/ko/barko/UnitDetected/AirTransportDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/AircraftDetected.wav", "sounds/voice/ko/barko/UnitDetected/AircraftDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/AmbassadorDetected.wav", "sounds/voice/ko/barko/UnitDetected/AmbassadorDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/ArbiterDetected.wav", "sounds/voice/ko/barko/UnitDetected/ArbiterDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/ArquebusDetected.wav", "sounds/voice/ko/barko/UnitDetected/ArquebusDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/AstraeusDetected.wav", "sounds/voice/ko/barko/UnitDetected/AstraeusDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/BanisherDetected.wav", "sounds/voice/ko/barko/UnitDetected/BanisherDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/BehemothDetected.wav", "sounds/voice/ko/barko/UnitDetected/BehemothDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/BlackHydraDetected.wav", "sounds/voice/ko/barko/UnitDetected/BlackHydraDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/CalamityDetected.wav", "sounds/voice/ko/barko/UnitDetected/CalamityDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/CataphractDetected.wav", "sounds/voice/ko/barko/UnitDetected/CataphractDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/CatapultDetected.wav", "sounds/voice/ko/barko/UnitDetected/CatapultDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/CharybdisDetected.wav", "sounds/voice/ko/barko/UnitDetected/CharybdisDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/CorinthDetected.wav", "sounds/voice/ko/barko/UnitDetected/CorinthDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/DaedalusDetected.wav", "sounds/voice/ko/barko/UnitDetected/DaedalusDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/DemonDetected.wav", "sounds/voice/ko/barko/UnitDetected/DemonDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/DragonDetected.wav", "sounds/voice/ko/barko/UnitDetected/DragonDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/DroneDetected.wav", "sounds/voice/ko/barko/UnitDetected/DroneDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/EmpSiloDetected.wav", "sounds/voice/ko/barko/UnitDetected/EmpSiloDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/EnemyDetected.wav", "sounds/voice/ko/barko/UnitDetected/EnemyDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/EpochDetected.wav", "sounds/voice/ko/barko/UnitDetected/EpochDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/FatboyDetected.wav", "sounds/voice/ko/barko/UnitDetected/FatboyDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/FlagshipDetected.wav", "sounds/voice/ko/barko/UnitDetected/FlagshipDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/IncineratorDetected.wav", "sounds/voice/ko/barko/UnitDetected/IncineratorDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/InfernoDetected.wav", "sounds/voice/ko/barko/UnitDetected/InfernoDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/JavelinDetected.wav", "sounds/voice/ko/barko/UnitDetected/JavelinDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/JuggernautDetected.wav", "sounds/voice/ko/barko/UnitDetected/JuggernautDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/KarganethDetected.wav", "sounds/voice/ko/barko/UnitDetected/KarganethDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/KeresDetected.wav", "sounds/voice/ko/barko/UnitDetected/KeresDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/LicheDetected.wav", "sounds/voice/ko/barko/UnitDetected/LicheDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/LongRangeNapalmLauncherDetected.wav", "sounds/voice/ko/barko/UnitDetected/LongRangeNapalmLauncherDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/LrpcDetected.wav", "sounds/voice/ko/barko/UnitDetected/LrpcDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/LunkheadDetected.wav", "sounds/voice/ko/barko/UnitDetected/LunkheadDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/MammothDetected.wav", "sounds/voice/ko/barko/UnitDetected/MammothDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/MarauderDetected.wav", "sounds/voice/ko/barko/UnitDetected/MarauderDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/MedusaDetected.wav", "sounds/voice/ko/barko/UnitDetected/MedusaDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/MinesDetected.wav", "sounds/voice/ko/barko/UnitDetected/MinesDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/MyrmidonDetected.wav", "sounds/voice/ko/barko/UnitDetected/MyrmidonDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/NegotiatorDetected.wav", "sounds/voice/ko/barko/UnitDetected/NegotiatorDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/NeptuneDetected.wav", "sounds/voice/ko/barko/UnitDetected/NeptuneDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/NuclearSiloDetected.wav", "sounds/voice/ko/barko/UnitDetected/NuclearSiloDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/PraetorianDetected.wav", "sounds/voice/ko/barko/UnitDetected/PraetorianDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/PrometheusDetected.wav", "sounds/voice/ko/barko/UnitDetected/PrometheusDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/RagnarokDetected.wav", "sounds/voice/ko/barko/UnitDetected/RagnarokDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/RazorbackDetected.wav", "sounds/voice/ko/barko/UnitDetected/RazorbackDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/SharpshooterDetected.wav", "sounds/voice/ko/barko/UnitDetected/SharpshooterDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/ShivaDetected.wav", "sounds/voice/ko/barko/UnitDetected/ShivaDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/SolinvictusDetected.wav", "sounds/voice/ko/barko/UnitDetected/SolinvictusDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/StarfallDetected.wav", "sounds/voice/ko/barko/UnitDetected/StarfallDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/StarlightDetected.wav", "sounds/voice/ko/barko/UnitDetected/StarlightDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/StealthyUnitsDetected.wav", "sounds/voice/ko/barko/UnitDetected/StealthyUnitsDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/TacticalNukeSiloDetected.wav", "sounds/voice/ko/barko/UnitDetected/TacticalNukeSiloDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/Tech2UnitDetected.wav", "sounds/voice/ko/barko/UnitDetected/Tech2UnitDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/Tech3UnitDetected.wav", "sounds/voice/ko/barko/UnitDetected/Tech3UnitDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/Tech4UnitDetected.wav", "sounds/voice/ko/barko/UnitDetected/Tech4UnitDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/ThanatosDetected.wav", "sounds/voice/ko/barko/UnitDetected/ThanatosDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/ThorDetected.wav", "sounds/voice/ko/barko/UnitDetected/ThorDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/TitanDetected.wav", "sounds/voice/ko/barko/UnitDetected/TitanDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/TremorDetected.wav", "sounds/voice/ko/barko/UnitDetected/TremorDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/TyrannusDetected.wav", "sounds/voice/ko/barko/UnitDetected/TyrannusDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/TzarDetected.wav", "sounds/voice/ko/barko/UnitDetected/TzarDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitDetected/VanguardDetected.wav", "sounds/voice/ko/barko/UnitDetected/VanguardDetected.wav"},
	{"voice/sounds/voice/ko/barko/UnitLost.wav", "sounds/voice/ko/barko/UnitLost.wav"},
	{"voice/sounds/voice/ko/barko/UnitReady/AdvancedFusionIsReady.wav", "sounds/voice/ko/barko/UnitReady/AdvancedFusionIsReady.wav"},
	{"voice/sounds/voice/ko/barko/UnitReady/AstraeusIsReady.wav", "sounds/voice/ko/barko/UnitReady/AstraeusIsReady.wav"},
	{"voice/sounds/voice/ko/barko/UnitReady/BehemothIsReady.wav", "sounds/voice/ko/barko/UnitReady/BehemothIsReady.wav"},
	{"voice/sounds/voice/ko/barko/UnitReady/CalamityIsReady.wav", "sounds/voice/ko/barko/UnitReady/CalamityIsReady.wav"},
	{"voice/sounds/voice/ko/barko/UnitReady/FlagshipIsReady.wav", "sounds/voice/ko/barko/UnitReady/FlagshipIsReady.wav"},
	{"voice/sounds/voice/ko/barko/UnitReady/FusionIsReady.wav", "sounds/voice/ko/barko/UnitReady/FusionIsReady.wav"},
	{"voice/sounds/voice/ko/barko/UnitReady/JuggernautIsReady.wav", "sounds/voice/ko/barko/UnitReady/JuggernautIsReady.wav"},
	{"voice/sounds/voice/ko/barko/UnitReady/NuclearSiloIsReady.wav", "sounds/voice/ko/barko/UnitReady/NuclearSiloIsReady.wav"},
	{"voice/sounds/voice/ko/barko/UnitReady/RagnarokIsReady.wav", "sounds/voice/ko/barko/UnitReady/RagnarokIsReady.wav"},
	{"voice/sounds/voice/ko/barko/UnitReady/SolinvictusIsReady.wav", "sounds/voice/ko/barko/UnitReady/SolinvictusIsReady.wav"},
	{"voice/sounds/voice/ko/barko/UnitReady/StarfallIsReady.wav", "sounds/voice/ko/barko/UnitReady/StarfallIsReady.wav"},
	{"voice/sounds/voice/ko/barko/UnitReady/Tech2UnitReady.wav", "sounds/voice/ko/barko/UnitReady/Tech2UnitReady.wav"},
	{"voice/sounds/voice/ko/barko/UnitReady/Tech3UnitReady.wav", "sounds/voice/ko/barko/UnitReady/Tech3UnitReady.wav"},
	{"voice/sounds/voice/ko/barko/UnitReady/Tech4UnitReady.wav", "sounds/voice/ko/barko/UnitReady/Tech4UnitReady.wav"},
	{"voice/sounds/voice/ko/barko/UnitReady/ThorIsReady.wav", "sounds/voice/ko/barko/UnitReady/ThorIsReady.wav"},
	{"voice/sounds/voice/ko/barko/UnitReady/TitanIsReady.wav", "sounds/voice/ko/barko/UnitReady/TitanIsReady.wav"},
	{"voice/sounds/voice/ko/barko/UnitsCaptured.wav", "sounds/voice/ko/barko/UnitsCaptured.wav"},
	{"voice/sounds/voice/ko/barko/UnitsReceived.wav", "sounds/voice/ko/barko/UnitsReceived.wav"},
	{"voice/sounds/voice/ko/barko/UnitsUnderAttack.wav", "sounds/voice/ko/barko/UnitsUnderAttack.wav"},
	{"voice/sounds/voice/ko/barko/Welcome.wav", "sounds/voice/ko/barko/Welcome.wav"},
	{"voice/sounds/voice/ko/barko/WelcomeShort.wav", "sounds/voice/ko/barko/WelcomeShort.wav"},
	{"voice/sounds/voice/ko/barko/WholeTeamWastingEnergy.wav", "sounds/voice/ko/barko/WholeTeamWastingEnergy.wav"},
	{"voice/sounds/voice/ko/barko/WholeTeamWastingMetal.wav", "sounds/voice/ko/barko/WholeTeamWastingMetal.wav"},
	{"voice/sounds/voice/ko/barko/YouAreOverflowingMetal.wav", "sounds/voice/ko/barko/YouAreOverflowingMetal.wav"},
	{"voice/sounds/voice/ko/barko/YouAreWastingEnergy.wav", "sounds/voice/ko/barko/YouAreWastingEnergy.wav"},
	{"voice/sounds/voice/ko/barko/YouAreWastingMetal.wav", "sounds/voice/ko/barko/YouAreWastingMetal.wav"},
	{"voice/sounds/voice/ko/barko/YouHaveLastCommander.wav", "sounds/voice/ko/barko/YouHaveLastCommander.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacAAP.wav", "sounds/voice/ko/barko/Replies/TacAAP.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacAAP2.wav", "sounds/voice/ko/barko/Replies/TacAAP2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacALab.wav", "sounds/voice/ko/barko/Replies/TacALab.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacALab2.wav", "sounds/voice/ko/barko/Replies/TacALab2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacAP.wav", "sounds/voice/ko/barko/Replies/TacAP.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacAP2.wav", "sounds/voice/ko/barko/Replies/TacAP2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacASY.wav", "sounds/voice/ko/barko/Replies/TacASY.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacASY2.wav", "sounds/voice/ko/barko/Replies/TacASY2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacAVP.wav", "sounds/voice/ko/barko/Replies/TacAVP.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacAVP2.wav", "sounds/voice/ko/barko/Replies/TacAVP2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacAirMove.wav", "sounds/voice/ko/barko/Replies/TacAirMove.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacAmph.wav", "sounds/voice/ko/barko/Replies/TacAmph.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacAmph2.wav", "sounds/voice/ko/barko/Replies/TacAmph2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacArtAttack.wav", "sounds/voice/ko/barko/Replies/TacArtAttack.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacArtillery2.wav", "sounds/voice/ko/barko/Replies/TacArtillery2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacAssembly.wav", "sounds/voice/ko/barko/Replies/TacAssembly.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacAssist2.wav", "sounds/voice/ko/barko/Replies/TacAssist2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacBomber.wav", "sounds/voice/ko/barko/Replies/TacBomber.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacBomber2.wav", "sounds/voice/ko/barko/Replies/TacBomber2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacBot2.wav", "sounds/voice/ko/barko/Replies/TacBot2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacBotMove.wav", "sounds/voice/ko/barko/Replies/TacBotMove.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacBuild2.wav", "sounds/voice/ko/barko/Replies/TacBuild2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacBuilder2.wav", "sounds/voice/ko/barko/Replies/TacBuilder2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacBuilderMove.wav", "sounds/voice/ko/barko/Replies/TacBuilderMove.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacBuilt.wav", "sounds/voice/ko/barko/Replies/TacBuilt.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacCommander2.wav", "sounds/voice/ko/barko/Replies/TacCommander2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacDrone.wav", "sounds/voice/ko/barko/Replies/TacDrone.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacDrone2.wav", "sounds/voice/ko/barko/Replies/TacDrone2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacEnergy.wav", "sounds/voice/ko/barko/Replies/TacEnergy.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacEnergyStore.wav", "sounds/voice/ko/barko/Replies/TacEnergyStore.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacExtractor2.wav", "sounds/voice/ko/barko/Replies/TacExtractor2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacFighter.wav", "sounds/voice/ko/barko/Replies/TacFighter.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacFighter2.wav", "sounds/voice/ko/barko/Replies/TacFighter2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacFort.wav", "sounds/voice/ko/barko/Replies/TacFort.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacFortify.wav", "sounds/voice/ko/barko/Replies/TacFortify.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacGantry.wav", "sounds/voice/ko/barko/Replies/TacGantry.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacGantry2.wav", "sounds/voice/ko/barko/Replies/TacGantry2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacGroup2.wav", "sounds/voice/ko/barko/Replies/TacGroup2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacHover.wav", "sounds/voice/ko/barko/Replies/TacHover.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacHover2.wav", "sounds/voice/ko/barko/Replies/TacHover2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacLab.wav", "sounds/voice/ko/barko/Replies/TacLab.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacLab2.wav", "sounds/voice/ko/barko/Replies/TacLab2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacMetal.wav", "sounds/voice/ko/barko/Replies/TacMetal.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacMetalStore.wav", "sounds/voice/ko/barko/Replies/TacMetalStore.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacQueueAir.wav", "sounds/voice/ko/barko/Replies/TacQueueAir.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacQueueBot.wav", "sounds/voice/ko/barko/Replies/TacQueueBot.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacQueueBuilder.wav", "sounds/voice/ko/barko/Replies/TacQueueBuilder.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacQueueDrone.wav", "sounds/voice/ko/barko/Replies/TacQueueDrone.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacQueueShip.wav", "sounds/voice/ko/barko/Replies/TacQueueShip.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacQueueTank.wav", "sounds/voice/ko/barko/Replies/TacQueueTank.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacRally.wav", "sounds/voice/ko/barko/Replies/TacRally.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacReclaim2.wav", "sounds/voice/ko/barko/Replies/TacReclaim2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacRepair2.wav", "sounds/voice/ko/barko/Replies/TacRepair2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacRezz.wav", "sounds/voice/ko/barko/Replies/TacRezz.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacSY.wav", "sounds/voice/ko/barko/Replies/TacSY.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacSY2.wav", "sounds/voice/ko/barko/Replies/TacSY2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacScout2.wav", "sounds/voice/ko/barko/Replies/TacScout2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacScoutMove.wav", "sounds/voice/ko/barko/Replies/TacScoutMove.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacSeaAir.wav", "sounds/voice/ko/barko/Replies/TacSeaAir.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacSeaAir2.wav", "sounds/voice/ko/barko/Replies/TacSeaAir2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacShipMove.wav", "sounds/voice/ko/barko/Replies/TacShipMove.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacSoon.wav", "sounds/voice/ko/barko/Replies/TacSoon.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacTank2.wav", "sounds/voice/ko/barko/Replies/TacTank2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacTankMove.wav", "sounds/voice/ko/barko/Replies/TacTankMove.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacTurret.wav", "sounds/voice/ko/barko/Replies/TacTurret.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacVP.wav", "sounds/voice/ko/barko/Replies/TacVP.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacVP2.wav", "sounds/voice/ko/barko/Replies/TacVP2.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacWall.wav", "sounds/voice/ko/barko/Replies/TacWall.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacWorking.wav", "sounds/voice/ko/barko/Replies/TacWorking.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacWorkingAir.wav", "sounds/voice/ko/barko/Replies/TacWorkingAir.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacWorkingBot.wav", "sounds/voice/ko/barko/Replies/TacWorkingBot.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacWorkingDrone.wav", "sounds/voice/ko/barko/Replies/TacWorkingDrone.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacWorkingShip.wav", "sounds/voice/ko/barko/Replies/TacWorkingShip.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacWorkingVehicle.wav", "sounds/voice/ko/barko/Replies/TacWorkingVehicle.wav"},
	{"voice/sounds/voice/ko/barko/Replies/TacWorkshop.wav", "sounds/voice/ko/barko/Replies/TacWorkshop.wav"},
}

// Exact, path-specific checksums of our prior releases. Never upgrade user edits.
var prior = map[string][]string{
	"LuaUI/Widgets/gui_bar_ko_advisor.lua":                                     {"fcb0bd2952f8c73286e7eef6bb86897d194068008061828fe9a3eebdfa01c272", "a8e5bda70ef6d477d95a783bf22cfd06cd0453c56149f76fcbfacd0075812fcc"},
	"sounds/voice/ko/barko/Replies/TacWorkshop.wav":                            {"c71cf7937fd0a5d8edff3cb4e71194a786ee9135b9c3f61bc43379f828a363f5", "42e6649813b70adf6a859c74ce282e48ba9eddf5d232088f21db7a281661473f"},
	"sounds/voice/ko/barko/Replies/TacWorkingVehicle.wav":                      {"c3b5d320fee70cd5b0d9afd87f43967129290c79f1bcefc14aed0b8d233ab718", "b018a7f76f58bd6525919e834546be30808a9a366a1904847bf37cc3a0e15b6c"},
	"sounds/voice/ko/barko/Replies/TacWorkingShip.wav":                         {"4da937bb5efcefc3ffe2e859c113b36e554d42df2ccb9139af0d1a64f04a2f9f", "365ecd3b87faaf2536085c98c02563d49c49dd76079a21dbef756a0a0f602ede"},
	"sounds/voice/ko/barko/Replies/TacWorkingDrone.wav":                        {"a6a1f3463718ef35365d963d5ee6d563c3613348e7d73f8d4eab9abbb622f254", "b637786acd7f104d1e5566e8f8eb173c3b90f101238759b93bb5b796181916c9"},
	"sounds/voice/ko/barko/Replies/TacWorkingBot.wav":                          {"aaf02eb622772d8210b007146cecfccc32dda5ca76224d81ba22c834c23b2394", "c116b025e5f87b6917acca929b2b9acc613b0718f457c627fb8a841ed0e38eec"},
	"sounds/voice/ko/barko/Replies/TacWorkingAir.wav":                          {"7b827b076916ad7027cd389d669373b0c1d243b54d97d51e928b9021dfe81723", "3caab6b150346e12884d24357a4b324706398c52909f135883d961ad49d0ebe1"},
	"sounds/voice/ko/barko/Replies/TacWorking.wav":                             {"93392fd4b64ee3e9bf5755da8ce16570ad16c614069e101e2b33cbc1b376cc07", "706e6c653a69c2b879d9ac311500ac9b04a4a2a201b3e3fa7187f1f126a7e96f"},
	"sounds/voice/ko/barko/Replies/TacWall.wav":                                {"8e3e888de7158d57d3c0141f94bd4828352b97aaf4c6d6071e0e645241adcf18", "bf2a2605b40f67d3bc886b7ac55433ef1487db961e4192787558efc8ed5bef9e"},
	"sounds/voice/ko/barko/Replies/TacVP2.wav":                                 {"687558ed91fe99348e278df8dc8d9ea0c10a9a69f9591922fb8dd02df2d76bb7", "07c0ee03c0be821f7864ba529c315091df3d7798b244971e18f21b63df9c769a"},
	"sounds/voice/ko/barko/Replies/TacVP.wav":                                  {"dbf9d090b61d42c88d1a31fcda04e64f38eab941033d7abd9c4b7a095a73878b", "261ff2d554d000341844c83bd51911ca4b92c5c6bca02f76ef039967a304ae90"},
	"sounds/voice/ko/barko/Replies/TacTurret.wav":                              {"a32a9ade22af500bdf98ce6cb0d3e33897cf845fb9788c72ad5ccb8275634904", "3e8b0fd5e314b8ead4cf30afe0513944eb77f419d5a608492ba830bb9c89fee9"},
	"sounds/voice/ko/barko/Replies/TacTankMove.wav":                            {"299088110dba2a7a55d717909d01d3487a0603dc6e6fabb89b2bce3cae7afcd5", "3bdf9246c05a2f0248e032f6ccbc67413c2780a98e5e4c187fbf9b081c97d8a1"},
	"sounds/voice/ko/barko/Replies/TacTank2.wav":                               {"687651b5edb3683cc00b6f98b525f5fb3c0ff67d216eff4feabde735d796c375", "8dc59ec84216d990e61d996577637e42be603252f8d4f6fef73694dd4a6758c2"},
	"sounds/voice/ko/barko/Replies/TacSoon.wav":                                {"32543476c35595b977c6eea5128ba55a24f8182326686236b39106a5f3b9a0b5", "a7145b74744df19c53af21cd01b517a67e0cbc3d797abcf0472de5bb951d6613"},
	"sounds/voice/ko/barko/Replies/TacShipMove.wav":                            {"8c853925cad327ef309cb1b411554f7ed291635c8e5729a28df5a93771fa4fb9", "73ff5fb4432299f9372598467ae1785c774323bcb47d9aa5cf9cdb3edf54330a"},
	"sounds/voice/ko/barko/Replies/TacSeaAir2.wav":                             {"bc8a2ca5482b0c70bbeb811d296ff1c36f744e6512f3bb61a9b9e29933224ff2", "592ed164f47cf6f4d2d5e2a0cf05a8bbe264c1b7e90222e910b77c80918fcf8b"},
	"sounds/voice/ko/barko/Replies/TacSeaAir.wav":                              {"7847f4e2a22b07fdfa0b2452f6e536eff951827510beab7cd6979145d4718db3", "89546a65ab1973b215e4f213b6a9522bae2896a4da3d5aba982d308cef8cace3"},
	"sounds/voice/ko/barko/Replies/TacScoutMove.wav":                           {"eedc83517057e1ac5a236e75366134b625d2e7cc29922cd0df733e2234868198", "231275f67873b8db2190138f102be1837e4509e6f3a52c06283541d011900412"},
	"sounds/voice/ko/barko/Replies/TacScout2.wav":                              {"8e9ec99e7d4f8b983890d0b6a03fcd0ca09571bd12dfe4df1e9ae78470b81e9e", "b61fc505a1fc0b4b8befec283939386c566e4249a887e280435d15af77aa0c27"},
	"sounds/voice/ko/barko/Replies/TacSY2.wav":                                 {"4d0a5940dd32931b20c077c29f392c09d2b64e9632c82d5600e061b6736dbef4", "143fb2c80954854391011bf6d84f90ae5a66126edcc7214a02e4c0c99e669d01"},
	"sounds/voice/ko/barko/Replies/TacSY.wav":                                  {"3e43b461ffcd130b93bea369ec39c6d4c7c9eaabbe88b29b22844ead3210f4bc", "0c041ecd4189d3fcf190aa440592bf1302b97fd0ae76de3446aa5d1ede7199f7"},
	"sounds/voice/ko/barko/Replies/TacRezz.wav":                                {"2f13b94f7b3d38b7e3297ccc4997cf8675df8823a1d6bb46e7a148bc1c12cbd3", "c77c4bfffd589369ed1ad1cac087a335ae5297e15f7630984a62038e4ebbe7d3"},
	"sounds/voice/ko/barko/Replies/TacRepair2.wav":                             {"c522d1fcc6f0aa872be92d5e8948537d79eac0c92fefcbd766f1db9fc7c1598c", "fcf6c8e62ae0849a60d4d0af4d8c2be4644144710541e23a5d6d8de8a4b139d0"},
	"sounds/voice/ko/barko/Replies/TacReclaim2.wav":                            {"f7abfb6b62743b161d5aa5ac7ea68ab50eacd895ca84c96cb22ab056d2e9b995", "89e1482e7552d851d6271db8e4c81fce84e6c936fde24f1a8d0b142917cd7095"},
	"sounds/voice/ko/barko/Replies/TacRally.wav":                               {"d97043e61dbce4e4040c39cd88596cefefb451d717d1199b21218395b3b78d8e", "88db92cf63c79b66889cf9dc92d5b8755ed19fa55c5bd250c6bd0fc38e3594d5"},
	"sounds/voice/ko/barko/Replies/TacQueueTank.wav":                           {"5d1a733f3515d306fbc8eea180bc2644bb627784ac4e17b0801832fa3dd92f4f", "89964d9fb7ee20bea6ae6f94a29f49f958eb3f935685e250f185490da0742563"},
	"sounds/voice/ko/barko/Replies/TacQueueShip.wav":                           {"522f787f75af32b0f7a3de374e2baa3f51611c9eb06c82a958e8679e2343bea3", "c54c6a11914bc5bb29c8a1bcaf1cd3bedce9b4807be01741c49c917f6372008b"},
	"sounds/voice/ko/barko/Replies/TacQueueDrone.wav":                          {"e29274575b4f3093a96a64048c6631c45f0fde9b82d0e25b6b1683da94569e71", "5c05642d6f29836c660d85db2856227ac5f017174029002680ff2a85563d831b"},
	"sounds/voice/ko/barko/Replies/TacQueueBuilder.wav":                        {"ef43413f99bd8166056942e741fdb7dcbf5cb8549ce7e648c5e7cbf2d92c9162", "df1c289607be1f52943daf337ded29bc39b27cf9a69a6a7c8ba2c54f8dac553b"},
	"sounds/voice/ko/barko/Replies/TacQueueBot.wav":                            {"ef9fba800868e8e828ae8b3c570f2b87ef35b5f60f84b80a8bffd776c67c37ab", "93e9b1320e60963e6e56d96be1452914406a6bd09eea43f97638d936c50cd8b2"},
	"sounds/voice/ko/barko/Replies/TacQueueAir.wav":                            {"600e00c417cba7613632a4910b965219cb3c0d955ec0b91f9b7f35ff6277d501", "21881053991c27f13e35e25b665eca5abb4b743e2b2ddbed6ae74abb0aca75a6"},
	"sounds/voice/ko/barko/Replies/TacMetalStore.wav":                          {"1cd5e22e67d8c53481c34eb96b46b008bde62ae28c86be2062df631b6ef3bf56", "9f0292006a658e0ac217e256ea04bd12dec46fbe8b51fb4cf995dd8fce451e51"},
	"sounds/voice/ko/barko/Replies/TacMetal.wav":                               {"b5383274a41c6bf79e84e52f4d9df60b9d1e8da09eed331045391077dd057e42", "7acc5851330930adc3889e84c5f1d6fb964932ef5f37c2ff66bfe9182d05831f"},
	"sounds/voice/ko/barko/Replies/TacLab2.wav":                                {"9269cee6b507bb3ea70cbf1e4eeb81617ad3af1f2ed8ea1cb031c0de8dc8baa5", "43262a2f8a00c062698e6b937aaa3609565877555038e39d112eb6fba6df167b"},
	"sounds/voice/ko/barko/Replies/TacLab.wav":                                 {"69755958f93d141d04860e470ca503bb375c098c798119476dc8813ca6dffc4f", "25230ae90df73a7ec89cc51fec92d5804dfd8ffe7e52302f4afdbe919182639b"},
	"sounds/voice/ko/barko/Replies/TacHover2.wav":                              {"e7af44c3a2b478681ecf3c5979635343d9d2ae49d8a492f30212716f3e5fbfc8", "cd2fc224cefd722470d48c43d53e9cd8f163c9270be3f25773f76af34d484013"},
	"sounds/voice/ko/barko/Replies/TacHover.wav":                               {"3e4c714869ac13f36d434697ee8eab61f92bed304884fc6bad27517a31fe3cbc", "5115da3783bb8c037d327dbb7f037a3c45d1462b9d99554d1eb50a8aacf47ef7"},
	"sounds/voice/ko/barko/Replies/TacGroup2.wav":                              {"f1e917eea6a4e4ad14d3abc3f170c7ba9ef7eaf043912a402d8551b6952228cb", "b602d4263f30575959ea543ba5267e82a3294a2eb165bd9fac96e13c8468396a"},
	"sounds/voice/ko/barko/Replies/TacGantry2.wav":                             {"d8791995f16bdfb11b14d31d3d0e4fd2b3bd26a5e973d178cc3991f5518c0672", "0863bfa1dad67abf9d88d81eb843785431d2272c773cb4e6836b4925f4aaffa5"},
	"sounds/voice/ko/barko/Replies/TacGantry.wav":                              {"67d552f83ead6a8e762f7400551cde5e49e70137ed2e010a08ac59d8d2907002", "62b02e115914581864e678d8d8dc9ba44cd36b1bb8bd1bd7a105652341e3519e"},
	"sounds/voice/ko/barko/Replies/TacFortify.wav":                             {"5813c2ebd1b0ba786b295e20c206468460a379f8d9d51f0ab35ff0cba019267b", "28ac374f043c1e0ebbfdae352954cd9703bca11123f4a71d05557cac9996a8f8"},
	"sounds/voice/ko/barko/Replies/TacFort.wav":                                {"5a4c0339da00edd3ed0112b01975a9bbd4df7564479af942309c9974beeeb388", "be260e0b451830f0462fc94026a775fa0b6790dd8020b79b6f0a503dadd1da53"},
	"sounds/voice/ko/barko/Replies/TacFighter2.wav":                            {"700874bd42d1cfe27b32d4356209851a6029a72880b84e914f835b93615f3b6e", "a98d0c0f4d6e55044be30dddb78b9a11866a01d689a08ca58675726d1e750245"},
	"sounds/voice/ko/barko/Replies/TacFighter.wav":                             {"3696622eab660841fcb6c82df7344f2b12770024d53b208f9dc454b626880e12", "d3739c1b1e8b0042995c05874825f15c4cea30dd43a8de4907884d50a72cb1d2"},
	"sounds/voice/ko/barko/Replies/TacEnergyStore.wav":                         {"d75e10b06cede014570d590f6984acca680e5527251c66d6c0e2c9ef62ca033b", "8dbe01dba8691e4cd63cac7a0a18e087163c173a32aa020adcda519e0db855b5"},
	"sounds/voice/ko/barko/Replies/TacEnergy.wav":                              {"aac3965a337028393209ba39961ac85f280257f4a196602a7370f8fc5364994d", "77a96f6c98b23b1ca26fef8fb7f3048b64814da86b01d6eebbf75b07e1ec23ce"},
	"sounds/voice/ko/barko/Replies/TacDrone2.wav":                              {"cacb6d155a3ed9950586de72b6293c00cc3e02eff35383f9a20a644cbb0ffecb", "a3611acd423b8f7f15517fe5a3dc0bf4758545708eec956912e75e1dfafb5f22"},
	"sounds/voice/ko/barko/Replies/TacDrone.wav":                               {"38334c0744cc0311d4bbb71f6c60378ec12bb850e44dec0199fd4e23863bb583", "1ca046cc95afbae283991ddfe723e5089413c1d0d30df9415f95a79d7effb3d8"},
	"sounds/voice/ko/barko/Replies/TacCommander2.wav":                          {"dbc62af4a352abe6f08b6fd6fd5905a206120472ae110e3cdf7d52280cc8e2af", "fd4fa108f0cb170218b2521fa1fa54b0889d76e9d01a72d05adfbbf811aaffda"},
	"sounds/voice/ko/barko/Replies/TacBuilt.wav":                               {"e392bc144f3cd48be87f63152de53b9667f6d7e33f5ba1c2c54d7646a6e37d45", "6e2fcc10928b31569af23687bcfa420434e263f30b5e1489dd75ab596ac0a3da"},
	"sounds/voice/ko/barko/Replies/TacBuilderMove.wav":                         {"bf66a5dfb65d02645d0a3bdd406bb6583d623f77316e850589f5af1930600924", "6426738c2ec24be3bd3242e174bdbc3ced6510bbaad2c0ddde9330a431d4f095"},
	"sounds/voice/ko/barko/Replies/TacBuilder2.wav":                            {"d42bfa757090367ef49f1c3a9cb5bd501ff1abd8350db66c9b85345a548f3340", "f4b72b1f443ccdfaaa8dcd1f29d13da9ee491e50971538b014db7be5e8b20b88"},
	"sounds/voice/ko/barko/Replies/TacBuild2.wav":                              {"a8e673b620dec7dd1759a41b77ee56718aa61f016a6fb252344d0d12a2ed51b8", "4b97902c2787efd454371684c03e091b3593521501612828570eb137904e5d42"},
	"sounds/voice/ko/barko/Replies/TacBotMove.wav":                             {"a3e6b4a4f76fa7bf786d36f637ab76c97a78fbc659fdab567e1293365d0dcf0f", "f78afa024526ab572da40f94c5c52151bc3c4a06bd6917321de6cb9e90a087f7"},
	"sounds/voice/ko/barko/Replies/TacBot2.wav":                                {"5d16dfe68fbeb98159592fe66e5ba75ef5d267daa2e8ca21e3404e43a34a761f", "e8b4d7bf1ba109ebf1f8080282b7aef84f2e1f9f961ca0437c096b0a26d536ff"},
	"sounds/voice/ko/barko/Replies/TacBomber2.wav":                             {"cec2628562ebe97f2aa63b358b6dcfb699382417bf721b19c8667975495e0acb", "a6ec429bc85297ec960413b90508dfe9c0e5470ecd6a590217576e6159c7ee71"},
	"sounds/voice/ko/barko/Replies/TacBomber.wav":                              {"4122b0dc0c1e0b26b807b63a03b7738993296ca8e7dd1777e0415e78cfdd0072", "7dbb1405c275ad020bb6e5bf81365926dbf2f8bfbaab93b4986cfaf5271f6930"},
	"sounds/voice/ko/barko/Replies/TacAssist2.wav":                             {"45c1ab2f49791968434bf5048e9bfebdd49a972245d431a5689767ac220da563", "4a7b2ed728117b7e9bd7a831e492ba81575850fc7cad59fcb94f391f974d5bfd"},
	"sounds/voice/ko/barko/Replies/TacAssembly.wav":                            {"36bc449dd893f756026d48c39cfb8bfdfa16e9aad142930b45839186cf6754f2", "2186abb46b64106f216db91bf0b04451ebc097b78adfc7cf879c7e5c70e050ee"},
	"sounds/voice/ko/barko/Replies/TacArtillery2.wav":                          {"3d4bdd2fd6f35a9d6e762b7e6e0929fc5a2b7055bf6e4f9d1ef3d36742485267", "d2b0c52c55f340a0712c9bc8d70c0eafc10d2b416044d8b82b8659ebd236a421"},
	"sounds/voice/ko/barko/Replies/TacArtAttack.wav":                           {"43393134991a275ea4ab18708d05c80074153111fc1bcfaeeb946c17557e9482", "fe9c61b633c44b43eba8f3befccda08df7cee2bb3de278c9fefee5946cdcfac7"},
	"sounds/voice/ko/barko/Replies/TacAmph2.wav":                               {"a96d2807850094595ae65f37babae07191555095fff03fb156ca2a4a6846ed05", "6098ece676a5e13171f569a718cc6632a573828061e732544d409bfe22405772"},
	"sounds/voice/ko/barko/Replies/TacAmph.wav":                                {"891c1670a46454f6ed5b8ad2e21a7a76ce421b06974c30a44594a00e769b8724", "1ec5e654e95671e62be30ed6fbc8cd1cedbc86055c3472d6312c7d7799f9e8a2"},
	"sounds/voice/ko/barko/Replies/TacAirMove.wav":                             {"e788a2251c48cd9e9da5c7e8e15f5bc560e723c06079ac6d6421a3b980381680", "721ab412c924cc37e662445bdc3090a91213eaa872cd25c93d474db7fbe612b8"},
	"sounds/voice/ko/barko/Replies/TacAVP2.wav":                                {"c03f71ef339241a4dcfd3ec53ef1c81e531e58c774dd44f443d391474b884b5f", "c7ab5f4a16c4f3f73a7e151a748e1d37d76b08d6043ef73cc5ed9b208b5ae7a2"},
	"sounds/voice/ko/barko/Replies/TacAVP.wav":                                 {"df3f832088ab3acb0e048549dc1a5edc90c9205ff93dcfaeb7829b8bba070ddc", "f268029210c124d6043ee66ebe65ae6bbc1d67d1bee9beab02f7ad5e28e496fb"},
	"sounds/voice/ko/barko/Replies/TacASY2.wav":                                {"c878936dccc1e74ad069d85ed1dbd217b8122162f99cf3ee58dd82fe6a327f3b", "fc9138f6dbc5bb93b2bfd62512b982714c64282e094efe63ea6d7ed55379a08c"},
	"sounds/voice/ko/barko/Replies/TacASY.wav":                                 {"2277a1942af75c61dec44119c301d155c6e74d9971c0a7ea71a58697a3ba90f1", "19676b7c1d17222d448800b91bfc3f0f7f3cc3e8e19bff4d2afcc5b65ed34b3f"},
	"sounds/voice/ko/barko/Replies/TacAP2.wav":                                 {"971c57cd516ab41cb764d9146fa07f62caf294a50fb99662085f4d4a27a790e6", "e686e4e3e17b0894032c144313f33593cc4533935655d3fa43e8f4417ebcaed2"},
	"sounds/voice/ko/barko/Replies/TacAP.wav":                                  {"9e8e6614659c99d7a83335c89d8477be36b9814e2322f9c360a72cd6889e5cd5", "b6ca8370aea69b3c6c81b3f8751f64f2ddc4c66c074ee833d85f261ddb656f97"},
	"sounds/voice/ko/barko/Replies/TacALab2.wav":                               {"d1a7e4e842c21e5cc302e6270bb17d7b6bb21a1ff52ad338c77a52a8a2385b6e", "9ca3800e0256e4e1020748328a6f95187956578e9d34998e724183bfce09c7e6"},
	"sounds/voice/ko/barko/Replies/TacALab.wav":                                {"55c99e74d95320f8cc15f317b715d1c51003cd1c5526261c8ae64a772954874b", "750c9447c1723537515e2d5868112cde6c5643edede31b560bc32c8cd0d420af"},
	"sounds/voice/ko/barko/Replies/TacAAP2.wav":                                {"f54f4d91141b822dd783a85d00a4c502c410e947e77e8969709855e9bb128eca", "ea281bf69e325ef9301b2256558ee72510a308d52b6fc29e31b66998bcfb1ed5"},
	"sounds/voice/ko/barko/Replies/TacAAP.wav":                                 {"82374c39e4e0a2b562eef601f87dd6c82211088f50bd1f19a957e182778e33df", "615f84b37a3f00b7aa877f41f0ef3f82001fe6abd0a0d22e981653a0cf473ef4"},
	"sounds/voice/ko/barko/YouHaveLastCommander.wav":                           {"69d8420b60331251335c740ec7893cafa99d9834531088f79e5696d71b440370"},
	"sounds/voice/ko/barko/YouAreWastingMetal.wav":                             {"6d3e7135881c06350d4a3dd1b583971b138450c87a5c031bd11c8a01cfd53c0d"},
	"sounds/voice/ko/barko/YouAreWastingEnergy.wav":                            {"4392e23283c0f77e38fa9316af19a7e57b575f5d697c5146ddb48199a84491e1"},
	"sounds/voice/ko/barko/YouAreOverflowingMetal.wav":                         {"5b002d83fa067756cd0044e22f61dd359a0152a2032dd1ff5a9495b72d655631"},
	"sounds/voice/ko/barko/WholeTeamWastingMetal.wav":                          {"055083093347802d87e62bb6f8978385c042f611f5f595ff2599bf9e14ee9a21"},
	"sounds/voice/ko/barko/WholeTeamWastingEnergy.wav":                         {"ffaf02e34ac2d6545f735db568fa5ce60d6f2544d1558438137cb818fc9dd55e"},
	"sounds/voice/ko/barko/WelcomeShort.wav":                                   {"dba50df08e815cba5844cc0b4ad67458aee3f0b7c30fac0239f233fd65800ed8"},
	"sounds/voice/ko/barko/Welcome.wav":                                        {"64a0f1bdbe76ac64909447aad534eb8ddb6b2e4ec1280842f267af535fa034c3"},
	"sounds/voice/ko/barko/UnitsUnderAttack.wav":                               {"dc177ea260aeb05093787a50c15542fa137b927e47ef6391d3430b820019cff6"},
	"sounds/voice/ko/barko/UnitsReceived.wav":                                  {"ff9e218bb16410469c0c889f1a4554813e4408a3e3e1e4024e1b24f239bbd33b"},
	"sounds/voice/ko/barko/UnitsCaptured.wav":                                  {"52b5a9075b5771a102a769f70fda9fb545a3a892c90fb17e1545353d0a293f36"},
	"sounds/voice/ko/barko/UnitReady/TitanIsReady.wav":                         {"efd063afcc6e0bf9a21d60cf96db6eca7ec6bb88194c419dee9b8740fa120b3f"},
	"sounds/voice/ko/barko/UnitReady/ThorIsReady.wav":                          {"dcfe12f0286cd6a2afe8dd9c2e17c58e9d59440d028b8401e3a6459eb8c15efc"},
	"sounds/voice/ko/barko/UnitReady/Tech4UnitReady.wav":                       {"73f8413a4e2fd46ebe2713be72acc4845e56adee5d76d7f07d44530d7d26f84d"},
	"sounds/voice/ko/barko/UnitReady/Tech3UnitReady.wav":                       {"2cc7059b7e7f34f72d55cb1696fc3cc8dd01f47a26b857cb4c667545febe6ca5"},
	"sounds/voice/ko/barko/UnitReady/Tech2UnitReady.wav":                       {"91ea77adbf13741b45e78c06863ed8f5bffa8982cbb08d68980e8ecae8b2f7af"},
	"sounds/voice/ko/barko/UnitReady/StarfallIsReady.wav":                      {"f551b35670a07def40b22a9786610b0ff5ef01cdf5c96d71f29d000f3561bfad"},
	"sounds/voice/ko/barko/UnitReady/SolinvictusIsReady.wav":                   {"2f126bb2c39babc266da531be0d1e4147ec97532b7462d2858821973c14da38f"},
	"sounds/voice/ko/barko/UnitReady/RagnarokIsReady.wav":                      {"8a5ac80fe0a5ea1d87e602d85b41991306adefb3750a814c144dabffafe84468"},
	"sounds/voice/ko/barko/UnitReady/NuclearSiloIsReady.wav":                   {"89c925a9f20053e743b0456f8f201354efd93aebbca601616f5b8491cfeb906d"},
	"sounds/voice/ko/barko/UnitReady/JuggernautIsReady.wav":                    {"4e4d332798ede7e16a551bbc81f2acd2f5c56bbf7e2946bb3b9370fbdf0b6439"},
	"sounds/voice/ko/barko/UnitReady/FusionIsReady.wav":                        {"9cb63202dbe1030aad1d0a526f6d37f319c1e3eb86be7a888f4f51e3a5a9da1d"},
	"sounds/voice/ko/barko/UnitReady/FlagshipIsReady.wav":                      {"33f8cb924ce64539264e718864d5857b7d75f07ea2a6b609cab9e185b96e43e2"},
	"sounds/voice/ko/barko/UnitReady/CalamityIsReady.wav":                      {"2b9e86e2a4113b0587cc1c0f2a7b7edb944301aa0769a7c4fa61d05aabecefe3"},
	"sounds/voice/ko/barko/UnitReady/BehemothIsReady.wav":                      {"fc4ac485985dd0329a8a87bcd534f35eac9024b59a4945456bcaf49f6c945c74"},
	"sounds/voice/ko/barko/UnitReady/AstraeusIsReady.wav":                      {"8d419e96b2eb6f4d04e16ede1c596f4f961cda1f685b050a82713578dd06a048"},
	"sounds/voice/ko/barko/UnitReady/AdvancedFusionIsReady.wav":                {"de694d47ebfb2104136e7a865382d021a3db1429150ba6eb7b94a642ab124c30"},
	"sounds/voice/ko/barko/UnitLost.wav":                                       {"1dfdc7ca184fe24bf4c61abf9dd1e1395f651d20800533d66034a69fa044caeb"},
	"sounds/voice/ko/barko/UnitDetected/VanguardDetected.wav":                  {"d7f8833656b3e7642bcde1a0cfd447ff7b65f3c345f8c9a0f072047ac4538887"},
	"sounds/voice/ko/barko/UnitDetected/TzarDetected.wav":                      {"f50d4abd41583457ad3bcc4081f05b458916122f0547536d22ca75ed5e8c4af8"},
	"sounds/voice/ko/barko/UnitDetected/TyrannusDetected.wav":                  {"adb33fdf1a6f67a576d94f92e3656d2a4e732de364c297e1c832933c27513eb5"},
	"sounds/voice/ko/barko/UnitDetected/TremorDetected.wav":                    {"86e343f2c848fe6b3522a3eb7e53a2d82b8f994ba5b80191e4fd6faaf8372070"},
	"sounds/voice/ko/barko/UnitDetected/TitanDetected.wav":                     {"d6377e857f18e460c71da12881172994f75fb553e30511f15d784b6058473bd7"},
	"sounds/voice/ko/barko/UnitDetected/ThorDetected.wav":                      {"c2f9ee8ccbcc8d18137020f51457782831382cf9a78d93f1124a3e767c0f89e1"},
	"sounds/voice/ko/barko/UnitDetected/ThanatosDetected.wav":                  {"e684fa4292a0959a89ebbb45c9f79097b5e680686d0d4e79b77da78ae7f199d6"},
	"sounds/voice/ko/barko/UnitDetected/Tech4UnitDetected.wav":                 {"f22bc2352040672fb644fa701bfb491a29b2478d9885ecc050274bbf81d01720"},
	"sounds/voice/ko/barko/UnitDetected/Tech3UnitDetected.wav":                 {"ab29858097283755a7d2b3e2d9ad492889741c2bbf664b58a3bee4a4195287ac"},
	"sounds/voice/ko/barko/UnitDetected/Tech2UnitDetected.wav":                 {"74fc5d385029abac1c6445d42713386107870ae034c14a6feaf90377e436461c"},
	"sounds/voice/ko/barko/UnitDetected/TacticalNukeSiloDetected.wav":          {"13ef3d274b35ec90d1dfc40e965d6ffc77820793962e68de41d56c37e27886e0"},
	"sounds/voice/ko/barko/UnitDetected/StealthyUnitsDetected.wav":             {"022db46c81fbeca4b55e6b273f2b9b655c8bd2ec88d7a06b9f64b0f8d6e23987"},
	"sounds/voice/ko/barko/UnitDetected/StarlightDetected.wav":                 {"d9dcc01dfb5a92aa3f082b832c7c086ba4e056a80bc919352459d7ba313e8d60"},
	"sounds/voice/ko/barko/UnitDetected/StarfallDetected.wav":                  {"04563e89012a290874e859fb69b04c9abd2275cec3c4cbe0276598f23995abf4"},
	"sounds/voice/ko/barko/UnitDetected/SolinvictusDetected.wav":               {"7600e36c57f3be007a0b1367ac0672b608f8bb8d43935a2cccf7818e4bbf390d"},
	"sounds/voice/ko/barko/UnitDetected/ShivaDetected.wav":                     {"e77c80aee4f63f157fa50d3e581a8e14a84b017a48e5a4fd34185a1ae3b8957c"},
	"sounds/voice/ko/barko/UnitDetected/SharpshooterDetected.wav":              {"9f32678458534521c6a13fce0ff5b738e6a6d52f5062742d215511bc0373fe50"},
	"sounds/voice/ko/barko/UnitDetected/RazorbackDetected.wav":                 {"7f61a246a9eef3730d7e8a22badfe96d1e4c6d473825b4b55c12ba2da71fa189"},
	"sounds/voice/ko/barko/UnitDetected/RagnarokDetected.wav":                  {"e1b705142695c6de8f7d9bcf91013365e1b3223d3daf45a7088a66d09e83a081"},
	"sounds/voice/ko/barko/UnitDetected/PrometheusDetected.wav":                {"c86803901bee110a5684166f1a0d97b9b81e7329001a7ad506011fc9ff6e0e8c"},
	"sounds/voice/ko/barko/UnitDetected/PraetorianDetected.wav":                {"8d192ebc3f7906604de190fb46346e818823112ea5cef8af631e0996115d4acf"},
	"sounds/voice/ko/barko/UnitDetected/NuclearSiloDetected.wav":               {"cd057f50f3b54f002f21f9e5754ed38ad646632b34f268140c6c663240147620"},
	"sounds/voice/ko/barko/UnitDetected/NeptuneDetected.wav":                   {"c1c17c6b1cfaecd5aa1ad6485b9603b22fba4576c4e3df5bb73e800a02a9cbcc"},
	"sounds/voice/ko/barko/UnitDetected/NegotiatorDetected.wav":                {"bbac4a8b0b00e17e3b8d83210ebf68f0e9c1c4c90435ad1d3b02a88d1fbd15d2"},
	"sounds/voice/ko/barko/UnitDetected/MyrmidonDetected.wav":                  {"8cae2dcdd95af130a5aa0b8f7f99b96ace7103ffdbc1546b72431c8602bcb561"},
	"sounds/voice/ko/barko/UnitDetected/MinesDetected.wav":                     {"d8494c559a372544c4bb9a15c2435123ce18997be5bbe946a77bd0efbd20f745"},
	"sounds/voice/ko/barko/UnitDetected/MedusaDetected.wav":                    {"81609707d58f3aaf36efc4f6ce5c6f6901eda7006e60043fa7b82336ee50c4b5"},
	"sounds/voice/ko/barko/UnitDetected/MarauderDetected.wav":                  {"cbccc5889bc41da50287cf5e1d3137a9f32d27477f6844463d954215211a766e"},
	"sounds/voice/ko/barko/UnitDetected/MammothDetected.wav":                   {"630cab30a548d7f213bd5364d15f50f7445bfe6ff3559dd53ece8f72c9c9fa92"},
	"sounds/voice/ko/barko/UnitDetected/LunkheadDetected.wav":                  {"f96ead2f76e2676ad97c4a2c4f655ae77c3b635dde16c3d266ad548349743a7c"},
	"sounds/voice/ko/barko/UnitDetected/LrpcDetected.wav":                      {"5bf101b17c86d67dfffeba3388a52be7d1d02dd8d80f8294d399cb20b892da71"},
	"sounds/voice/ko/barko/UnitDetected/LongRangeNapalmLauncherDetected.wav":   {"81a7dd9ab11931d08b734af87584fdde99602906cb42e8ddde4d072f4a14ad7f"},
	"sounds/voice/ko/barko/UnitDetected/LicheDetected.wav":                     {"2ef08579a9b87fbac4ed551989fb3784b4f0a6b1985d9053554e64e7286d953c"},
	"sounds/voice/ko/barko/UnitDetected/KeresDetected.wav":                     {"acddeadd02fe22565c70ce0e9c3ba6a3c88eccf58a835f4ee3b00d7dd7789981"},
	"sounds/voice/ko/barko/UnitDetected/KarganethDetected.wav":                 {"ce9d2bd2af37c8c08dd0a3efbe89294ccd6a307bc1456c441c6f764e79c2198e"},
	"sounds/voice/ko/barko/UnitDetected/JuggernautDetected.wav":                {"3cbbf5c83182b931944c1815f24eb6c1811f6868cf141ce3f92f3ab0b7aaa91e"},
	"sounds/voice/ko/barko/UnitDetected/JavelinDetected.wav":                   {"cf240d7e30685cfd55fedc0628472d235e8112a1cbcea45e165b39f822ee4b3b"},
	"sounds/voice/ko/barko/UnitDetected/InfernoDetected.wav":                   {"25cd0ba7f33ff2d083a4a91a9dedf8be7b3b4c741f2b2e2d10b0f228c3cb7067"},
	"sounds/voice/ko/barko/UnitDetected/IncineratorDetected.wav":               {"0c85acf4751ab9fc6fa23854b00e01e03e961ba6bb34fecc36719b9ab3c6cbdb"},
	"sounds/voice/ko/barko/UnitDetected/FlagshipDetected.wav":                  {"f6936ec4c0739c859506d15c446fa600f636024af6b1202b3eee3728cc1d193d"},
	"sounds/voice/ko/barko/UnitDetected/FatboyDetected.wav":                    {"3645d8e10654316e9b47e0b275aca5c74458ff4c6273b91d8d1106c774f49fc4"},
	"sounds/voice/ko/barko/UnitDetected/EpochDetected.wav":                     {"8bd6aed0087815f28757e45352cdb1e06c3d741b9d2f9caa3802bad8a0d994d4"},
	"sounds/voice/ko/barko/UnitDetected/EnemyDetected.wav":                     {"3177c6edd13aa6dade3144e175b2a426b6a2fd11217e11e589787c63d01d01f7"},
	"sounds/voice/ko/barko/UnitDetected/EmpSiloDetected.wav":                   {"b41f09bba4bf6bf6cbe0e4d1601f10ca72e62282b83b97d28b5c9e4f83428be4"},
	"sounds/voice/ko/barko/UnitDetected/DroneDetected.wav":                     {"dbb6e3eb74e68c0d9cfeb5fbabb3ae92ec47f60a39ab2f429ee06dd3da942abf"},
	"sounds/voice/ko/barko/UnitDetected/DragonDetected.wav":                    {"bc75c5c0357b83d7e41ae615d4d3cdb4e1927db302cc3a1d2143b45a2021ac4c"},
	"sounds/voice/ko/barko/UnitDetected/DemonDetected.wav":                     {"dd3616db1d3867e223c1f626148fd110da9d33c7465d39787e85d23995ad9e3f"},
	"sounds/voice/ko/barko/UnitDetected/DaedalusDetected.wav":                  {"e976e398e0710a069b3cc9d948359c1bd9baad82cbdd80154ddbab701ad45a48"},
	"sounds/voice/ko/barko/UnitDetected/CorinthDetected.wav":                   {"7598fac150454ae4fe72f88fc33475d80b2cb2e5adc94533594303a9048634b5"},
	"sounds/voice/ko/barko/UnitDetected/CharybdisDetected.wav":                 {"84f1239a1a09f95dfba48268173c8fcdd7e4667da307f920af80029657cd8968"},
	"sounds/voice/ko/barko/UnitDetected/CatapultDetected.wav":                  {"2e8a20a09f7728ceae2e9aeb80bf8940a8c72a7e791d8f2f80cc3163bd51ac03"},
	"sounds/voice/ko/barko/UnitDetected/CataphractDetected.wav":                {"bd5a45481fa5589574642c025d000f979570d1ed681a1fd85e4cee727a40bea6"},
	"sounds/voice/ko/barko/UnitDetected/CalamityDetected.wav":                  {"8a2ad0e41d090cd0424356e1fb596846f17f253a79cd72759f09d3bb64e23fc2"},
	"sounds/voice/ko/barko/UnitDetected/BlackHydraDetected.wav":                {"15f3d4b0e372e15e578a386efb460021395983b80b98ff7df21e7993f5bb7dbf"},
	"sounds/voice/ko/barko/UnitDetected/BehemothDetected.wav":                  {"09ac33353506603da1bf97bb228e3a619653a64c094da31863df49e7ff7c482c"},
	"sounds/voice/ko/barko/UnitDetected/BanisherDetected.wav":                  {"3a4c309698740b637e870fb3159ad96dd95aec0adf8ef7d3a4b89c8e5fed1e37"},
	"sounds/voice/ko/barko/UnitDetected/AstraeusDetected.wav":                  {"5096cb35d2f621ebcbe0b3ef31eaef27a833e08001ce55d9370c87a4e2901968"},
	"sounds/voice/ko/barko/UnitDetected/ArquebusDetected.wav":                  {"a6c7e07fa537b169506f9773badf533d8e8c5c8e02ff0768e06fb31a18e5c166"},
	"sounds/voice/ko/barko/UnitDetected/ArbiterDetected.wav":                   {"6f2aec26f901d3d59b0f94c795920d1aa048f3f13007bcbe37fd2bdad5a03fa9"},
	"sounds/voice/ko/barko/UnitDetected/AmbassadorDetected.wav":                {"2bd1c958c11a54f0ef1e6068abe0d86219148095dc00d49fc98d067e80b38ced"},
	"sounds/voice/ko/barko/UnitDetected/AircraftDetected.wav":                  {"a66b20dcf77415f46789a1fd3431540fa4ae32e87556bd7b01af3cd0cc8faf7c"},
	"sounds/voice/ko/barko/UnitDetected/AirTransportDetected.wav":              {"bf20dd19d7d0520f4bbec160bd34ae74632bbe11230fa133fc98c7579eba3b9a"},
	"sounds/voice/ko/barko/Tech4TeamReached.wav":                               {"79e81ad25e6f24c64b8a15f32f5d00268dfa473eaad5b9c4eac92998b1863e43"},
	"sounds/voice/ko/barko/Tech3TeamReached.wav":                               {"4da73c31389e67b7df475745d8cf55a25cd0668f44d08fa4b6ff391e74dabba9"},
	"sounds/voice/ko/barko/Tech2TeamReached.wav":                               {"19725c998bab70bf2826e483c428467277ce56d40096b2312ab5a409e2149999"},
	"sounds/voice/ko/barko/TeammateTimedout.wav":                               {"1fb6a45a4eb0216356311d75ae747e5f1d31686b57e19faf17b6db3d7af139fd"},
	"sounds/voice/ko/barko/TeammateResigned.wav":                               {"cd99bba981658da6687e4a5d3b9b38de2016e32fdcce09a977e59f87362a8267"},
	"sounds/voice/ko/barko/TeammateReconnected.wav":                            {"60a3ffe7388d5112b4a8e7720616d32af290d33a7ebcbfa2e23b5359dbcc3e0a"},
	"sounds/voice/ko/barko/TeammateLagging.wav":                                {"c80fa8b261cd8189faa69fdf2d4e9c3f624ae2433fbfe418da4dfd421d212054"},
	"sounds/voice/ko/barko/TeammateDisconnected.wav":                           {"2ae5c882f262f19470ee4bbd4ef9125a053c2894c1ebd3b751e9cb7857236f22"},
	"sounds/voice/ko/barko/TeammateCaughtUp.wav":                               {"ccb337cbb3774a8efd606818519a3c77bcaaeda64ee558f3a8ec16f1e2919d41"},
	"sounds/voice/ko/barko/TeamDownLastCommander.wav":                          {"2535c68377fcad2eda125a859fac0ee6a79a740a990890a028a395f6c1db7aff"},
	"sounds/voice/ko/barko/RespawningCommanders/EnemyCommanderTransposed.wav":  {"0051cb2a53b34c3b7d8a2ce1dd2302326b437cb3fdcc92b9c7ee5c70345a27de"},
	"sounds/voice/ko/barko/RespawningCommanders/CommanderTransposed.wav":       {"a52a2c1ec06b8cee22676859f6c4e29cb419f2ad7db1a4d3577a4ff593a724bd"},
	"sounds/voice/ko/barko/RespawningCommanders/CommanderEffigyLost.wav":       {"ec031311176dbb3214e62f97a4d1e2d152a81b9b9b85dee1d66e42541225ca3a"},
	"sounds/voice/ko/barko/RespawningCommanders/AlliedCommanderTransposed.wav": {"74ef61cb8b62f825d33a54b513ed784f5ba8c40a847b2e7a6818e47e21b98185"},
	"sounds/voice/ko/barko/Replies/Wait.wav":                                   {"e58156720b6f0148e3e06f0cbad671430df70250557a50629046446baca806e8", "1586deb053a205029e2c710056304b9f058926d8865e7579099b54a9b26cf1d6"},
	"sounds/voice/ko/barko/Replies/Unload.wav":                                 {"e7bb989803848eb46bb0feb6fc923c002467ab84c4d021619b31d3a3e20edfc0", "bd83d3c8c09d502c45f0a420b36cf1d28705849cf34d2d2b7df88c4a3ca56873"},
	"sounds/voice/ko/barko/Replies/Stockpile.wav":                              {"406390a471b57235213b176406a10740a21f7521ed37038a238d765999f88aa5", "68cbfad9ac2d26ff8da0696a13365026e0e6571fd41687cfb19d4791b16e33ac"},
	"sounds/voice/ko/barko/Replies/SelfDestruct.wav":                           {"dae1640d1ff08018a49784639489fc965006eb8ce5e05c35c74c0fc0eb9a22b9", "66754ae942ccb84fafda45e823b814012f0e9c55b7c10f4485d3820be82e0798"},
	"sounds/voice/ko/barko/Replies/Roam.wav":                                   {"0533c21d2deb80f6584e2941fa486d90e5a09f2908858b0b2d4c947e8e63af18", "72ac8163144351322a6e1c863c6a0e634472520fa339181298e41c6db47cc75e"},
	"sounds/voice/ko/barko/Replies/ReturnFire.wav":                             {"c20b260f06955cbf82880bd3bb94ee24eccae4c803dc49ca674a887bf7ad7c60", "dfb8fa5c6f638b53fcbc7a10fe485fdee288dc062c93bcdb6b1f245f32d61fb5"},
	"sounds/voice/ko/barko/Replies/RepeatOn.wav":                               {"506d0c38b2467d1ca2bf1d251ce51ee30aeb2f80e53ddbb1a5bd7cd47da70ba8", "a47e16cc2e99c037a506c62af573e3a5f7c1b6b7d1394015f0a8db7405b9d57e"},
	"sounds/voice/ko/barko/Replies/RepeatOff.wav":                              {"8f52921fa27ebaec95715bd3382435ba688c8e26ca3b636ecb6dea104c2b8a78", "f1146c7a3e0433220e7e7a1cb7dde95dde65ed0a94d4a167305f013e7c3c239e"},
	"sounds/voice/ko/barko/Replies/PriorityTarget.wav":                         {"c4286326ae2308ec9abde7e74840bff53b75c466d47a4381d2792e0d758cb439", "98a8cce4442c7eb620707a4e63634baca3d31c7bb35538e2cd1b4796788f0cfa"},
	"sounds/voice/ko/barko/Replies/ManualFire.wav":                             {"331a7899fb5e02b86bc6fc686ba105e5873525448ab2ee356080a22524ec8c21", "37ee1336c1df0588820a7b66593d8a7997f5470c1b3e8fd1de5b4e9cc4155eb3"},
	"sounds/voice/ko/barko/Replies/Maneuver.wav":                               {"430955082d95f9f49f87a599940bf59d4b773a735d54cfcd075fbe42bcdc73dd", "bfb37fce6cc0018dd5693896488889b5751ee6e2549fdf4b67935a52a4e52e56"},
	"sounds/voice/ko/barko/Replies/Load.wav":                                   {"1024f7565bb452bfa247881033e8354be306b7e5d7114da572f4fdb44d69d1b3", "03944faead5b7ebe6cea6b5c51eae6af3bd59d2a9d3579e6dc00130abfc78113"},
	"sounds/voice/ko/barko/Replies/HoldPosition.wav":                           {"4f13af18e62d80aa663394f40d2153b53c8c9d321606c2ba24d4e428daceac0b", "264eb733489bb1c31e5ca9aba7e740b9a98a8b5b28939e73c6f68c8d579cacb6"},
	"sounds/voice/ko/barko/Replies/HoldFire.wav":                               {"6ad8a2db4cfb1ccafccf9cb27d534120cbc8b91270811caea69816a2dac35d6c", "24fb5850a9d92eb50dd53b23f22b3f2aa18e8e54a03940c2e6e9d9a968bcf72f"},
	"sounds/voice/ko/barko/Replies/FireAtWill.wav":                             {"7ce90ddcf8550311dc9cdff752cab43c5c7fb990ff31052bef6cd44bc187ce2f", "65a9abf41e7b1f87aa51562d382c208f0229226b36b7d5f1d62becaabb56a675"},
	"sounds/voice/ko/barko/Replies/FightSupport.wav":                           {"db1babef6a2f03ef6b4a623134b13169838784a247ee86080cb04c7c16fcc9fb", "20abf025d30adb5528dcf197b2abaadb1d255e3ba5c81c4810084644698c3965"},
	"sounds/voice/ko/barko/Replies/Deactivate.wav":                             {"472fa5da0a4b97db74e6d1548535fa6b8664d8000ac75622dab60462af0e0b67", "dd2c7bdfd31bb050881f230c8502325f53e23679df77c9b3c29ae4398ec145e7"},
	"sounds/voice/ko/barko/Replies/CloakOn.wav":                                {"a8e3f8609d419d4dbe62e3d16ba54e056cdf150ef60663c17da68fb90f5e532a", "15d9f72b01df3357032629f43865aa6d38a49afbbe84b7ea0905c81283792c8c"},
	"sounds/voice/ko/barko/Replies/CloakOff.wav":                               {"1e20ed6cf8e54361ed1fe2b1b4a295dfe82dec0513f55dc6128dbad7ddf2c1d8", "cc2e03b3c40c5049917af0475944ee2eeaa6488502d7dcc7de1d19f09d776a6d"},
	"sounds/voice/ko/barko/Replies/ClearTarget.wav":                            {"d69ff51992ab800e96c87ef57165118567cf5799fa85bd1c77062e477cff1a2a", "58d9e2e1b2b839608f7524dc3887f4763248ec06b4ff710af67398fb21bf1133"},
	"sounds/voice/ko/barko/Replies/Capture.wav":                                {"ab8914a9fc55ff3129088d08596327ba63d706330ed1a3fe76ce9d00bec9a141", "1539cd066026f9babb3400c7109bcfcea62fd5b964ad0b59041f05154861991e"},
	"sounds/voice/ko/barko/Replies/Activate.wav":                               {"f6fca5019addab8172740226567e7ba370e70ba1fbab1a62775ff4eed1b45444", "8630ec5b87af484c0a950d82e38e99b1bd908f7a88f04fa7ea02fa9d53a77943"},
	"sounds/voice/ko/barko/Replies/Acknowledge.wav":                            {"3e0e8fc4fcf56f4b028a3881e568d896e13ecc5b427e9be71d3f70e2bf293507", "b7586e73a7fbd2804b0cae1cd1f828b809b025efb0b51c623e29bf8c44eca946"},
	"sounds/voice/ko/barko/RaptorsAndScavsMixed.wav":                           {"94de206882a6f33547f45d3cf79b14016e14d387b3b0eca255708f30791de1a6"},
	"sounds/voice/ko/barko/RadarLost.wav":                                      {"7b5f61f030d356e56caae22fa65d86bb3f00fdb20e2911ac72b79000d831d1ef"},
	"sounds/voice/ko/barko/PvE/Scav_BossNoLongerStaggered.wav":                 {"379aedc892ede97eefb494406b28c47f5cd76ca38551530a93bc67c9a60e7a52"},
	"sounds/voice/ko/barko/PvE/Scav_BossIsReady.wav":                           {"a706d59c05035398493902cb7b31068a5a284e0ee5e84e5f928d68dbe1bf9647"},
	"sounds/voice/ko/barko/PvE/Scav_BossIsDestroyed.wav":                       {"ec13e5d97ee5fca0b3d5aefe743f32d62f9d058c81cb2779aa251d43081e6a16"},
	"sounds/voice/ko/barko/PvE/Scav_BossGotStaggered.wav":                      {"dfc3f7153a8707e7fd6f697598cf58964d119e6ba62dd527d0bc7de149e6046c"},
	"sounds/voice/ko/barko/PvE/Scav_Boss98Ready.wav":                           {"4eda8c96d06fb6d3777ffde84e22f3baf5c1fbd2fd829db80af0d0f413540fc5"},
	"sounds/voice/ko/barko/PvE/Scav_Boss95Ready.wav":                           {"46addca22fe0fee657e21b1652e002848b59d09b99f5e766acaf1f621a06622f"},
	"sounds/voice/ko/barko/PvE/Scav_Boss90Ready.wav":                           {"34360e3e989b17b6a2019ba2a0ef4c5a60434848663c2956df854024216f5fad"},
	"sounds/voice/ko/barko/PvE/Scav_Boss75Ready.wav":                           {"85a1b13efbf14136f4ed99bf80bfb3e59455165567a3c38463fd3420ea643bb8"},
	"sounds/voice/ko/barko/PvE/Scav_Boss5HealthLeft.wav":                       {"154bb1490e639a31f0defb90d78dbc236fbf314eb529af3a7c5ddfce63df42dd"},
	"sounds/voice/ko/barko/PvE/Scav_Boss50Ready.wav":                           {"e537d6058664e9ca6a3460f9c6a392410fa30b442ec522015dbeb7fef08b4be5"},
	"sounds/voice/ko/barko/PvE/Scav_Boss50HealthLeft.wav":                      {"387d2f2ea5e04b44bd1211fa5a0efc8abe2ecd5e2128b87a710874839db650b1"},
	"sounds/voice/ko/barko/PvE/Scav_Boss25HealthLeft.wav":                      {"350c23e023994406c191fcc1c35cb5c8e135498e8aefaafcf055a6f1a17daf7b"},
	"sounds/voice/ko/barko/PvE/Scav_Boss10HealthLeft.wav":                      {"07a8e1c0d003ba08eae7dbadabb5d7d6ae9bc4f93999b69c87d00ef421619fbd"},
	"sounds/voice/ko/barko/PvE/Raptor_QueenNoLongerStaggered.wav":              {"523afde624c65a70cbaf5295e7296737bcfbfd468983c5c328a76ac683480922"},
	"sounds/voice/ko/barko/PvE/Raptor_QueenIsReady.wav":                        {"e8d2dccd69330dcf11352038c0c72cddcc9f9e58157883e7bbf014e8d4f2172d"},
	"sounds/voice/ko/barko/PvE/Raptor_QueenIsDestroyed.wav":                    {"f89ef3c9e74dbed73d85ddeb3e1e4baaeb0af6f39e25b6a676807e6ee00f1082"},
	"sounds/voice/ko/barko/PvE/Raptor_QueenGotStaggered.wav":                   {"e075a8089f7a999c2bb184386b2071c7d1290b715dcb46fe08347dce3fea11fa"},
	"sounds/voice/ko/barko/PvE/Raptor_Queen98Ready.wav":                        {"7cf78a502b1ffd5af948c7400c6f1f1eae6424ac3df298e46a35f71b7294c69c"},
	"sounds/voice/ko/barko/PvE/Raptor_Queen95Ready.wav":                        {"d131eb091256fd4bf8457a1e0034e3e11ad4442f2e59c1b557d7578682021407"},
	"sounds/voice/ko/barko/PvE/Raptor_Queen90Ready.wav":                        {"cd2935b03e1282e8451ec56d944ec861e377ebba2c5e6d5975f40931d1001bcc"},
	"sounds/voice/ko/barko/PvE/Raptor_Queen75Ready.wav":                        {"6301a26c0b5586f363dbce62fc8023db2b0247787bc9c0c0a3d0d4f1fa3e4213"},
	"sounds/voice/ko/barko/PvE/Raptor_Queen5HealthLeft.wav":                    {"c4ede44f4c5e6e78e3f593ae4ce2d2a0cfc39eb7a851a33a3cecf6196f80df3f"},
	"sounds/voice/ko/barko/PvE/Raptor_Queen50Ready.wav":                        {"800f0d051c2a8625be2353cc4bbfb9f6f504c89f98f968df5dad216fee8a0bfc"},
	"sounds/voice/ko/barko/PvE/Raptor_Queen50HealthLeft.wav":                   {"47d66c5e97083bf3c05c818f42c7f2fd7c27fe77a38fa98098c0a90f010db41b"},
	"sounds/voice/ko/barko/PvE/Raptor_Queen25HealthLeft.wav":                   {"65f9ec2ccf55b94313ec7ee124028f370ebf953deba06864321d7f7ee61f343e"},
	"sounds/voice/ko/barko/PvE/Raptor_Queen10HealthLeft.wav":                   {"5ea8a08fb733af64342352acb50bd65c0c44469f92b607ebe5e797a9ec57b36b"},
	"sounds/voice/ko/barko/PvE/AntiNukeReminder.wav":                           {"53c85d98931301dc9fee20365fb5637dc8bdab2b19cf114b92f702e9f57d2079"},
	"sounds/voice/ko/barko/NukeLaunched.wav":                                   {"6d0529e886d7a5b7dd3880c7f4ebbddfe30bffcbdfecdd4192a0ff70aa8159fa"},
	"sounds/voice/ko/barko/NeutralPlayerTimedout.wav":                          {"15f2c061dee40e777d4fdb1e49341bd4b1652d6ae4c619d417a25f6c876f38b9"},
	"sounds/voice/ko/barko/NeutralPlayerResigned.wav":                          {"72207f267fba9949af9174a2ae89a2d95aa19bca74cc4db1b9f8fb9242bae547"},
	"sounds/voice/ko/barko/NeutralPlayerReconnected.wav":                       {"a7ca233f77ef9d3b1600f37e10710e92bde1af2b92a73d7fa8243e99ab99a42e"},
	"sounds/voice/ko/barko/NeutralPlayerLagging.wav":                           {"2de6943b4b7975c1db6d0129abc0f327354158a32a3cf83372ae76b205d5cc60"},
	"sounds/voice/ko/barko/NeutralPlayerDisconnected.wav":                      {"e34969ae071bbedd546eeb2098c317e95abb5bd11be0c2b78fd7d1d8f6fa3d8e"},
	"sounds/voice/ko/barko/NeutralPlayerCaughtUp.wav":                          {"94b185e93999fd5c060a7a4748f53761e5c942cce2e8b91d666f1f45e2af6367"},
	"sounds/voice/ko/barko/NeutralCommanderSelfD.wav":                          {"69a8778f965ab2022d313768b1cec01fc19a4a888a745002a08c4229361adad0"},
	"sounds/voice/ko/barko/NeutralCommanderDied.wav":                           {"f6d598ad2fb9bcfcdab5d8d2ef7b338a13ba00932698cda933dbde00a3bf6309"},
	"sounds/voice/ko/barko/MetalExtractorLost.wav":                             {"24375f1bf6df4d6ea37f041d88cbef8b1f34d7c1185acf71fb3d7c555d5942da"},
	"sounds/voice/ko/barko/MaxUnitsReached.wav":                                {"7b1073facc4cde8916463fb3ce4a297760043c4ffd2f0944b39ee2de79030e44"},
	"sounds/voice/ko/barko/LrpcTargetUnits.wav":                                {"4f8e3ee248f430365482968a105fdd700aee3492f9196b3c312843b0d604f516"},
	"sounds/voice/ko/barko/LowPower.wav":                                       {"b5b0a2397aea4ee83322835eecb261752e4e75025f6553bcbee613dcb512906a"},
	"sounds/voice/ko/barko/LowMetal.wav":                                       {"ce1d191c8131cc47477ec8c52b58d3a9c445c0bb2f954ddc8735a3c895d1c3ad"},
	"sounds/voice/ko/barko/LavaRising.wav":                                     {"4f1adc064e8a56976fd7a8873b432199de686f4c57836c03b38d37fc0100efb3"},
	"sounds/voice/ko/barko/LavaDropping.wav":                                   {"5ae63d797ccf32ae575c153fb4e2408165797919b055f97e394552b58634597a"},
	"sounds/voice/ko/barko/IdleConstructors.wav":                               {"0b420bd63cb7886934a346efb3c738a22d076e130ed50543101fef8699a42dc4"},
	"sounds/voice/ko/barko/GameUnpaused.wav":                                   {"2bc6bc195d15ed780ac90b02a0d83e1d7dd4ee7eea0827dd8f23a7c485e86979"},
	"sounds/voice/ko/barko/GameStarted.wav":                                    {"3e12046185aa84e0d1d4bdbd4ba4f903f4af09a624dd2e49bb74cf88189eb739"},
	"sounds/voice/ko/barko/GamePaused.wav":                                     {"a87f576124802288b6fb15ae94f384fb2fd1b2bb42c4f2d8bdb706fc22ea7bdb"},
	"sounds/voice/ko/barko/FriendlyCommanderSelfD.wav":                         {"5451dc6bd4beb7992c0a93118d5cfba4e2893975e5224d4682c8a8a708bd7a8e"},
	"sounds/voice/ko/barko/FriendlyCommanderDied.wav":                          {"4bacc802f54c056b6b5b3b2619d0bfe487e22fa401a7e5c034742ffd752ec88f"},
	"sounds/voice/ko/barko/FactoryUnderAttack.wav":                             {"8d77d05a37e88b79fdb1263ea2420a8e9469f156a857b2744a46186ba2179127"},
	"sounds/voice/ko/barko/EnemyPlayerTimedout.wav":                            {"e32e7b0daecc912d6306f28e8558fc9d32b0fa188020aa3f3ba6ac184e074978"},
	"sounds/voice/ko/barko/EnemyPlayerResigned.wav":                            {"4404cd453d1f7fc6a11b533222604f5a2be41f913afea79978c08cb0842db7f5"},
	"sounds/voice/ko/barko/EnemyPlayerReconnected.wav":                         {"a4f038969ed0d62675d11bd6a7ec2dfd50ee60d0ab5d5bf19e11b44e90911761"},
	"sounds/voice/ko/barko/EnemyPlayerLagging.wav":                             {"7f9bb3c14e92b3dc04b20adcd7386c1d7926474b6dbb5295f3544327a4b3886f"},
	"sounds/voice/ko/barko/EnemyPlayerDisconnected.wav":                        {"0e186c0ca5a2a975351bb89297b8f32f84b50584982e211f492a5356b6dcd1e8"},
	"sounds/voice/ko/barko/EnemyPlayerCaughtUp.wav":                            {"3877ac3219fdf46bae9d5ff955db2ea0da9fea56a5f2e1ce744bdc23baccc310"},
	"sounds/voice/ko/barko/EnemyCommanderDied.wav":                             {"2fea0102d66b15f3bd983b2155cefe98ca1e6e99c89f26ee46e248d983393e18"},
	"sounds/voice/ko/barko/EconomyUnderAttack.wav":                             {"422836cefb567a6af5372029a5ecfa4746ae34fc4b38cc447ef9111f36b2e6a1"},
	"sounds/voice/ko/barko/Dominion/YourTeamEliminated.wav":                    {"19b62e975f521603e4b4cecfcf33777959afa8024bb955f1194b7276822d0b52"},
	"sounds/voice/ko/barko/Dominion/LostLead.wav":                              {"d4b7d174b14ec9b9d6888a4e38bec16587193388c18a98cd5b03c4578083a60e"},
	"sounds/voice/ko/barko/Dominion/GainedLead.wav":                            {"d336bd4d2374fddfaad9c61ffe31b9581b261a7b767a9b04f662c76ef45b3c09"},
	"sounds/voice/ko/barko/Dominion/EnemyTeamEliminated.wav":                   {"588270ed74837b18e7020b054965402d664ec51b8cce28b92858716cd1584e81"},
	"sounds/voice/ko/barko/Dominion/EliminationDanger.wav":                     {"d4cb5c9f19204086f032c705469dbcec4e517074b3cc656746d41434fe9b34c2"},
	"sounds/voice/ko/barko/DefenseUnderAttack.wav":                             {"e74c788c3349bbc46167c97ab2ea3597ff50d12e571bd7d0a3153bb97813a43f"},
	"sounds/voice/ko/barko/CommanderUnderAttack.wav":                           {"582de32588440bcca041f919b974c08bccb2e37448673ac033e0b8e8b31678f9"},
	"sounds/voice/ko/barko/ComHeavyDamage.wav":                                 {"14a66b78e33dc293feca4ecef848b2d6b71bc7ada736a52cce7aa3e8e2587290"},
	"sounds/voice/ko/barko/ChooseStartLoc.wav":                                 {"5db64b2eaa1ccc24ced5fed2c463ba866cfd2c7107f7c04efb050f6718712a1c"},
	"sounds/voice/ko/barko/BattleVictory.wav":                                  {"73167e3e231d2e788dd69b42ae73c69d907cbc2d6d720670a3dc35fa5450059a"},
	"sounds/voice/ko/barko/BattleEnded.wav":                                    {"ecefe8e5d2d4e0e624eaf9ad82c1fc80ffd90b28e6faeb06b5fd82371af62ee7"},
	"sounds/voice/ko/barko/BattleDefeat.wav":                                   {"e49443245f4445d0e68ba7765d2955f4866174d5080b8704e8c133fb2df1c69b"},
	"sounds/voice/ko/barko/AllyRequestMetal.wav":                               {"f54155b48cb66f38ccf91eb9e109de83a3b2774fc8d3b28611a0a6ab36e79925"},
	"sounds/voice/ko/barko/AllyRequestEnergy.wav":                              {"860e489b34de974acc9158b31d169ea5acd566c8f06772786f7ce3f5e3786150"},
	"sounds/voice/ko/barko/AlliedNukeLaunched.wav":                             {"63224a961334f854bd71ae0292d58bd5d27bd8ad3011cae87a063c62c4582fc4"},
	"sounds/voice/ko/barko/AdvancedRadarLost.wav":                              {"897a1db12897028abc3ce72370e20ad5d7354101eb359c37bf25d0e43c26bb3f"},
	"sounds/voice/ko/barko/Advisor/ShieldPower.wav":                            {"88d4198e732b86809dadebb1a9786c87ebdfb66557033fb67bfa8b15a051923c"},
	"sounds/voice/ko/barko/Advisor/Shield.wav":                                 {"30516170f193f49c2ec42b068474a1f9f8781c0bdebf61d82616a1ab9aeabc6a"},
	"sounds/voice/ko/barko/Advisor/Power15.wav":                                {"4c566502cc065b75ff272785522fe677b2c5bd18240fda377068a1530a650f90"},
	"sounds/voice/ko/barko/Advisor/Power10.wav":                                {"30d7f1ad14e403e614d73bca7e237acc76738ec4bb1d728bbf0cfc21a9550ddc"},
	"sounds/voice/ko/barko/Advisor/Power.wav":                                  {"a3c7d40f0f236d2a7a818fce98ce532d518892d4cda219ea52181d56eb3ac49a"},
	"sounds/voice/ko/barko/Advisor/Metal.wav":                                  {"265622b4ba73093fc071390cfd75dd500f79157740666ecbda4a65c69d112578"},
	"sounds/voice/ko/barko/Advisor/BuildSlow.wav":                              {"63f1e63945d03bf294f3478b320ff94969ae4d82de3a82bb9c416229753639e7"},
	"sounds/voice/ko/barko/Advisor/BuildPower.wav":                             {"fc6198b47b5ee6dd65c1cdaac0c2d5efa14125f095d5ce0461eba1d251ac4d00"},
	"sounds/voice/ko/barko/Advisor/BuildMetal.wav":                             {"e4199efc7a90c1f3df2c209ddcbec381281468c9b942fa7a7c8bf2a0cc58d7f6"},
	"sounds/voice/ko/barko/Advisor/Build60.wav":                                {"e0bceaac647c18b9a7067e0f1e4d53f12ec33ee05c201fcf461bb63e0712db94"},
	"sounds/voice/ko/barko/Advisor/Build30.wav":                                {"ff3869110fef4e919a22040a1b1485f17cc1f5ac180a3c74bd954db14cd92683"},
	"sounds/voice/ko/barko/Advisor/Build120.wav":                               {"7e26153e82cc7c436e0a6248ff3f28f30133ab87bde14f71189d8d3e8003ac9c"},
	"sounds/voice/ko/barko/Advisor/Bomber.wav":                                 {"62b8f47c451ed9ebf519fe54bf1881c7856cb66ee92d41ebee7b18b7e6e96b92"},
	"LuaUI/Widgets/gui_bar_ko_options.lua":                                     {"7e83ecc55513337a3e16de0748b46cf32a0e0db19619d4e02b2dea690f235b19", "35e30ab600ca358d577896ee684768be95f4b8f2f10c79045ffe704aaf20067f", "57e618902d9ac299f892c50ef16489b6fb0d2adb96b32a93605a76b09357d4f9"},
	"sounds/voice/ko/barko/Replies/TacExtractor2.wav":                          {"1729fe43d6cc084212dbf9489eb89d5623da18078753572f57fdda713e8d9d43", "3d2f3be96c6b06320a7e09734f40af060f94f597cfc0a59f3bdd83fe80286ce3", "2fb69db947c869d083c0f5405d83febf8ff6cf819d9252e4d9f53ccf5f7962c8"},
	"LuaUI/Widgets/gui_bar_ko_captions.lua":                                    {"97e82b077aee2c7dc4110d556b2605c6911705dc8aa265e1d72729a41a73ca3a", "5d2f4b856d071e8f3708477d2e56e5ba1ce21ebc102d589166de7c684bc7e20f", "3855e413ace1ddce3ee61b441fd42f0637ab0be5540684f1894548e375ec219a"},
	"LuaUI/Widgets/gui_bar_ko_widgets.lua":                                     {"702957ad35c2a9d8cb70d1d5c76854a00a3a5ed66049a04ab4258f8589974d71"},
	"sounds/voice/ko/barko/Replies/Stop.wav":                                   {"52ba30da01ba01a924012a49349832c185df656a9ae78b1dc3b0603d84b61975", "74575e0edad52de6ee1c1675194ece5c2f9bb007d7c4eceaa2e19797c1d6966c", "13b756e4c4fe801f1fa6fff955546fb6e2f4d4dee5163a3c9acf870f1aa135c4"},
	"sounds/voice/ko/barko/Replies/SelectVehicle.wav":                          {"f7c529485faacd42798c3c7e1a384d4ba7dd8e28d5483a0e1d369534591e9e55", "e62de03dfa6627f02ff675a64e2a65bc0d518a0a63e581103ec974da09410aa0", "fb5b5705b2d1436b4686aa1f8982b2898ee6f6355a9513ec77a021909e370157"},
	"sounds/voice/ko/barko/Replies/SelectTransport.wav":                        {"179db33d0365cc8e5bf239bf703304db0da935fc264c59a875d5544f5acccd59", "dadab125fcbd632e3b04b95aa9768643e1354dae51802dfc1fb8890d400e1325", "7afb609c18162209431281fceb7a7d05d431dfc129b417bbff039cda3c05a6c0"},
	"sounds/voice/ko/barko/Replies/SelectSub.wav":                              {"56411055e83f5ac718121e967c0b66ebf6a8696de4a493e00acee01e25e3a3ed", "e6113b29189264e7d0a4a27d8e705b622641964a75a5fe3e4609864b3c8da9ec", "ea47a554fbd233b0e4a4a33bdff4365bfc762d35558dc69976ee4a9ec7803b42"},
	"sounds/voice/ko/barko/Replies/SelectSonar.wav":                            {"c1507dbba06d66f3b17b2226a930de00b436c973bfc08f4e43ffefe32f47064f", "c62a4bec742a7bfc46c72600aea9241f10aba42358c2086fbfec32bd25b2042e", "7bbfc138cb1174c97b175a04f4d6732d6fd3afda80376c7b7b3e633888377cee"},
	"sounds/voice/ko/barko/Replies/SelectShip.wav":                             {"4f46cf8670fa97d2c6697f582c71d2b084b9fd9e0d8e918cefb46b0d2ca180ac", "0698c6b82b28a5dd5ed5e14e2bf59077000b51b72d9e992037872ae9babbe115", "e4e66d32c2eb3ccf652488e60266f10f0946a4b25b10d94b325b415bad61e535"},
	"sounds/voice/ko/barko/Replies/SelectScout.wav":                            {"82d8bd5c1ebeb5dc252ecb0df39ff9779ad0d03f3d7acd3872ac209d0723e617", "00b02cc22f3024b85ac494f0f44177398954633dc7a91826fba60d7cbba851b1", "9971e75aa9831c0f0275c2a7ecd99ac165ae6022ff4da31ef9145377a89b6ad1"},
	"sounds/voice/ko/barko/Replies/SelectRadar.wav":                            {"008f98e1f70afa6b47d62810e6bed85fdc5078b3e8ed7f9a22db0792bd00984b", "5fcc8519cec8d1dd7779bff8edca1e756bbf95f1ec85fd1c280cfd40d2998a20", "a0a94b214c1d5fbbbc1c1ad8b673d1f7989e8ecc74b4e7882bddb2801f1f0a8f"},
	"sounds/voice/ko/barko/Replies/SelectPower.wav":                            {"7ff868bacd3ce620075116254e7cc91f4971edc480d5ee5bf30e1a621441cd6a", "59474d7e2c388ed0f460181d307b6c23433bd3e2744742c21e860a2f5e96431e", "73ca42ab589e07975530ee1deeb4774bf39bc998ef08c4848ed7d8a92357c8cd"},
	"sounds/voice/ko/barko/Replies/SelectHover.wav":                            {"15436f20b390055f96c50b0f97f87551e4008a853a1aacd389e075c0ae75e25d", "354eed62e8a75fe278b121d00f9e78e5ede3e08ccbac7de4160077a48d71bd7c", "e9f68ab082d9cb1cf0b27f98fc0859d623e65116a5d72980b653b9df4bb06309"},
	"sounds/voice/ko/barko/Replies/SelectGroup.wav":                            {"639dc640e37d256ac2165ff7f474f836f6bb5738b55db9ba12d10907b2cd4a2e", "4d6ee7c71cfb7f120ff565646989b302b3d8155fc8098f954196be81324bb993", "888d4403c3b82bb21e38db146f03fa39f7d0a98647216662b8205d51b916d99d"},
	"sounds/voice/ko/barko/Replies/SelectFactory.wav":                          {"2a14645fca4e431042146f2e4d9f71e5a35a549a34494cf003dcdd5479aeb215", "c45f325fa7d3bc5d76732e73f78d5c9490a927f2c56504676ff03470bd6f1160", "d6d7a83c5acb0887dc7f4cc36f852cfdb39ae02cfa2ef7ca9dd3194e7d6658b4"},
	"sounds/voice/ko/barko/Replies/SelectExtractor.wav":                        {"6e2bfb0582e015d0c5786d2ebdba083fe470174fd8e392000c36032676f6a634", "cd0bf9265f70a8bbd6715b1c34e612592eb4777fb0c67bae79691f3029b044f6", "b5a62406c0824359e6a4c0a3bacb4f6989daa881b2fde62fa442a212a81ebc6e"},
	"sounds/voice/ko/barko/Replies/SelectDefense.wav":                          {"df1f2b24be3317d525faa9926ed204911a70423947dae5939bc3309623617944", "6f8de6e8a9aacf0e8ba5db2218385a924341935d625a86d79fa10cfb5fb042a6", "668a86f0dbb1569dd1c37b7fb2a3b2fce845faa870eb09edef3a9b2667367d24"},
	"sounds/voice/ko/barko/Replies/SelectCommander.wav":                        {"9118d07e46798c01efa7e37f1e669b7e85e924983fbc957625ed858d0be3e20a", "d3f3fb355c56aaf3e57737d4105f890a23dccbfe280db9953fb17ce19313313e", "1f599c9bf50a14c944ead0a7a719e3e1f797e1b5e2a5490dbd3c7f738a0cfbc9"},
	"sounds/voice/ko/barko/Replies/SelectBuilding.wav":                         {"c64f84a4cc796ea0cef4a3413999ba430d6799d09c415d358098be18cb2717d5", "0db19097b6246a8af3838fbedcf596bff91b4601f000a770bb3e9812d56b9ab7", "924ca818f5f631477beecb0f931edbb7e07f2ece6b5b76cf6110f193e4cbd5c7"},
	"sounds/voice/ko/barko/Replies/SelectBuilder.wav":                          {"e36259ce0ddb6afffbb506f12fe38964ae77be4779aaad7c86814f43166ee135", "83329e32bb88d16248a3a50b0e2bd5e1ffa1068c5f41a68af498f588d9d18cf4", "042c7fd067a1077789a684ff2892560c546ac27042bd76e4f11acc73d533f801"},
	"sounds/voice/ko/barko/Replies/SelectBot.wav":                              {"0e1571298a03ede70a9bb0002de77d8b00d5ff1c7a85663061ead4fbf9992494", "12e658662b0b48b61ca1547b2187bdf2948aac4bf67d865452e0756d07b4107d", "80d655fa9ffd405412d2fa51a43f2e281ca23b57e0a0e8d53969d9b532e917df"},
	"sounds/voice/ko/barko/Replies/SelectArtillery.wav":                        {"be604abc4804c7d4ee8f44d1049490af7a98343820964f2e8d0b89fa12577016", "af4e0f602b946af9a67b4200a2f026bfed17abe57e508980bad880d498837265", "32e10fc64a91ece6018e7984cc6bcd9d77c2c50ca49d99602f718b962d873697"},
	"sounds/voice/ko/barko/Replies/SelectAntiAir.wav":                          {"4c19a72bf4d027b4900e8f9f7d468d1b8657161011454be57dcf12379c3fef9c", "65bb3d684b414e15412ffdb2422329a9700bb5d48c07e1b5d5c283d86589447b", "21d8481c0cccc2cce2f0204c341abc0f6dadbbf840a6318ce84adb206f2429d2"},
	"sounds/voice/ko/barko/Replies/SelectAlt.wav":                              {"9a61b9284326140a857a90835b30363865e1e9f9eb8ab1f5676a2b4d8161bfd4", "46ecbe81ad7f76cd5ea0ec5cc1f3a6b4f4afef44e25b9c38e935964fb778abb0", "63203a055356fccd98fa568b9d17c5460218ff5353607ff4f374b0235353dc7e"},
	"sounds/voice/ko/barko/Replies/SelectAir.wav":                              {"e59b27ea7806ed45e6a9ba38d1eff1c030e6db4b118de75d2deb2e87c04b396a", "cab97023e21dd99559321e7ea8fe32046d36457162eb8ccd2fd117f9d2c8b777", "060003a220f2414ef031b7f9ee565ebec82b2c08a56004958c580672ea383922"},
	"sounds/voice/ko/barko/Replies/Select.wav":                                 {"3c513c4c5779cf192da03b9f6b34038d40c0bc583a35fa996edcdca0d1037b9b", "a8534e71fbba8cb61e0150a5a5b5e021f94f2ea7606eb1c0136786f12c3fcec3", "bd9d40d32ed19edb9b8d9a6b3afaf8d646b71efc8fb910e7278da33c70356b0e"},
	"sounds/voice/ko/barko/Replies/Resurrect.wav":                              {"10c7a5039791fb40275e1d572c33074321be908d1e7aed7310bd0159ecc5c892", "866899c16dca91f4b0ac6c236402b35b20ea0d58e7c9ad073c55975494cbe64e", "96442bb497174e6698bf1152b44af6b48c6a0b63ca25c94b9713b1c1a0fb26a1"},
	"sounds/voice/ko/barko/Replies/Repair.wav":                                 {"2428e8a18300fcfe9bdee618aabfdbfc53176bb3613c52bf61c70c1c777b0f85", "6bc7a9fd7ea3f33800d23861f1b7c30f871c63b2a73da8a6d684f11211e87b1a", "61fe7898b34ebc82c031dd5a019645ab40e2bff54faaf61eedb2795ba9ddec4d"},
	"sounds/voice/ko/barko/Replies/Reclaim.wav":                                {"6366d2226243805e4e31534912befd9035843615b0505bd0690294cda98d219d", "65a5cf23c006a4bec5b8de6600e991beb5252eae666e2c2a2fee35ebf2842895", "b88e584b5930f832e521e4900bc29485d3420afc24dcc6746b6730f9cf3da62b"},
	"sounds/voice/ko/barko/Replies/Produce.wav":                                {"e822182b7eb219d02649f74aedbddbaf7e8754837874284a9145739e558abf61", "b869754bd539e23dc8dc8e122adb778afe4e29b12d0c30ab3cb69b50acae52ff", "61a25a6d3ea4020ae0e46035e3c4f80f1b1b2fb9d2a2769bc53b881837840a92"},
	"sounds/voice/ko/barko/Replies/Patrol.wav":                                 {"88833db74a1086848d936cc23a92533cf329ecab79c2e942ccf112b57480c7e9", "55685259bd0a82102347c2c8f9929aeb4f74635d0348bf7b9cdaa02de1157465", "6e9251773d1b54334a16f49c1b7b5a0159b9f7d45bfa44526e0a55e33b0b635c"},
	"sounds/voice/ko/barko/Replies/MoveAlt.wav":                                {"e6f4565a32e8fab275da6bb012343007566a46b7c88aaae53f7dbb10a2e24fd4", "8412e3d39e16640d60f67be627d9066b8f2e07f8bbacdae2dea2f501c575abda", "61267fa61bf3ea1c12f3745dd76e3043327a1b7f0127dc02ba70d1026d85724a"},
	"sounds/voice/ko/barko/Replies/Move.wav":                                   {"e29139e6d733e74f19c53ef167d4dbd46ef76ab4062f7e8672cdd664aeb92e13", "50db16f22b63007cdd1c8951910b5e4c297dfc8ffaa7142e75d5965341e65664", "e6a87b25b76140de7351f1b31882c6750a33180f16da066a4c3fc31534b03914"},
	"sounds/voice/ko/barko/Replies/Guard.wav":                                  {"863b33ff9749ca0815f9c557b3ed49b03fa5ccb1f6107df9e47851e981395ed7", "3504b290e724cd9dc739f9c57e4a487d40f98468966f6045f9e45c06a39de387", "37aa41468f843004e49efeb06a0839f02f7e5172933e9b99c028a974019830f4"},
	"sounds/voice/ko/barko/Replies/Fight.wav":                                  {"caab4b9f618b6805e9c780a12bad75fc5704168f7a6091de9d9da858754c773b", "ae57d61530a50e9eaae28393fd59f3b07a85d8bb35e09f722b9cc43a854480c0", "97f4793a1f7f5b8c12c45a45698d26665ef9397c1bb3374ede375ca30d1ef543"},
	"sounds/voice/ko/barko/Replies/Disintegrator.wav":                          {"a555c6ce9422ebd6b8276c50accd6d20d6cb8ea15d62c3f2d8c8b502c0b28bb4", "f19ed33e506ca22f4aac787a222d55fc7abe1b96cae5343c62f55edd7b726601", "efe771b6ebcab45c37deb3443b8c4221cf20b318ee17cd90108b49fbbe9cadf8"},
	"sounds/voice/ko/barko/Replies/Build.wav":                                  {"d3a32290eb85c01f98582dd40dbcc69f85e6e45d254f18ccbae1656e418b964d", "a575f351284d9291722dfc2bbe634178494c0ff636e56fbab68213b9419b1e39", "7ea3a8051ac82ac553ebe99ecc199aa893ad1870412d35b34ce2684c016fbaac"},
	"sounds/voice/ko/barko/Replies/AttackAlt.wav":                              {"a39d48acfd66fa77bb47a89ebfe2e3d83db15306729b62f9a9785bcdac741ad9", "37a271b4561ded9f2ba5da3b67ebe801c5f000b16ebcbce0255c78c1987e200d", "997933a81bba223453ea8b79c1f9356b2db10525d5ac49bbbe526581c1e70817"},
	"sounds/voice/ko/barko/Replies/Attack.wav":                                 {"d3cab9145cb5284c4ce8b0567166f8b4126b4bc7a1b0f488c9efd4113f357844", "cc5ad5076301e509117e23a82aebf435a4eb25574def062feb00b2d3775e7c84", "e87dca606fc4a984da0ba97ed856682da206aed0830da9c1428ec6a83154c5c1"},
	"sounds/voice/ko/barko/Replies/Assist.wav":                                 {"ceee4078d0b2a0e36f7d1db860e65e9d33c15a4355a11022c6fe7d38f7fecdc5", "59ce4eb6929e60a5649dd30caa326d861194f64e1b093e8f65858f9aff32a4e8", "eab7031e4bf39b532c9e3530a0eb2a26a5e956fcb889e70dac52dd2401249daa"},
	"LuaUI/Widgets/snd_bar_ko_replies.lua":                                     {"12522646b47ce881ac88b8ea5009222f35762ac9de486508761ce0d22609d02d", "ac49feaa49f3d205958e3c2d6253faa5e832366469e2433132e5f5e0f7d422d1", "966f3c09bb2fbf62dc61add20cc915328a9aaa7485192c15263e54f27740f297", "c1024462a1094ad1f7b81d2fff6c3e7a71e3c449dd6c17805360e54b18d1b5bb", "553be64ffce23cd0d79d7aa64b511ac9588d50d5c73ec9c981c00e05a1dcdd42", "5947ae7c94b4d713b34e362065e39eda6d1b5893bb4ce0fd25c56dad9cf4ec00"},
	"LuaUI/Widgets/snd_bar_ko_missions.lua":                                    {"a8c3b7c8a110091586d275f39ff335feb89d60e9aca2e5242d5f6f5f949fcb12", "28c0730eefbeb0ff73d6baed388495d54760f649b3e600b86236af5bb483adc2"},
	"language/en/interface.json":                                               {"bb872d94b3986cd2078ddf3ac6b2a53ae4fb7b54d3f0aeefa7f7031cf811bf9e", "1b46083a30c92858cd5739a5c5290a4e9995e7656cb540f8296a44fc263a18dc", "bf1620418900cae44dbb85ba71bacb22631c08b1b70abd09b6936e8b47e5ba78", "2333dd8f3149d2338342bf40bc801d221b2223d6a0685c200dc39cf49167bb88"},
	"gamedata/scavengers/infotext.txt":                                         {"227a4084cfa4986f02931ac4e9fe5e1a0bb9d8ecd83f1e50ebe03a90b51c9d4d", "881cf7faa984d434df8e0d006819e4ea063df0789833ee012ce0be084151c1ce"},
	"LuaUI/Widgets/gui_bar_ko_resources.lua":                                   {"a7894dc08165583edcbd2aefdc7fee3f5e9b5f09be46d3cf73a913a004667731", "6ea806dd07b39bf1d70675db06b752d7f436700db8de7951c05fb5bbe46bfcf9", "468a36961e48d0e900ca26966d8c779440a4ba9194b8f8e7ae8a5f35dd1a053c", "b495bd3d3688a53793b593e6e52e1c607be5b23d7580f73fa0a5db7844584d49", "dc2436b5ec22b78df593156422afec96ddd515deecf1440dbd773fb4bb178955", "016d3e2538e5438ee6fdb7ccf8b02125c1b94ccefe9111dc86c2acc0523c6004", "88fbcd772b83492709e60bf0fce482a7e3ad45c66c3b147bf82fb51ea3c214b4", "78033a6c473f0c700b6af97de1868c7499322cebe3196c72e563a37d43e813d4", "65b0251704d222dc3fc9c09fba5a788ed1b15061055ff9000c22f5887a1fde87", "2113195a645babf4988c438f21869b707d6e2e48fd8c317bebf4f390ed56e5ad", "6b8dfbe44ad6503938264d32b6611389993418e293db886a7b4afeb78670ae0d", "5053e20034533c746b522ea1a6c100f052792bf31558bba91d53a49c0fd59c00", "da2bc7fb73aa99feb9e903fa4cd6a5b0abbdcba33ee9d975202db507bbd0eafc", "ece6a2525280cd60f0d4a0d8a242892b7bb560d9e3b3c541ae4154df9e043131", "aa1c9fd911f6b40061a9bc356710172660dda299137bc2c8effcd4a8044ca914", "515ad58aaf5611d15618457f73a3bb908b8ef92a929a07ba92d9214ff4f5d156", "97d4e774bdf83690f80f7213abb2a5a435f2069d86180db15b4d0a0cd88baffe", "c86fa78d77b7862c754dea9e4e82e69c4d01082f1376d92d1667ca0dd677850a", "873c865b8017046a45d743dee2460df1c953eaa1eea876bd5f37b89c70181097"},
	"LuaMenu/Config/BAR-KO/GPL-2.0-or-later.txt":                               {"aaf135472f81c5b4a0dca9367e5bb5e9750032b5bebe5442b36e4c0a47430df3"},
	"LuaMenu/Config/BAR-KO/NanumGothic-OFL.txt":                                {"eeacf16032901d0ed0456876ec77b8f0fda6b3fecec7d972f8543eb602e6c30f"},
	"LuaMenu/Config/BAR-KO/display.json":                                       {"8a2de32f9a996a2512fce79f8dea1724102f4e3dc71a9b439df8b300138d1cd7", "6497ada0fb6e52140553813b59da8b17a106a687ea3e06e429855b4cd944dd44", "7d361b63cc9af40e18f0cf17f848156633a9a8ff7cb500d4fd8aa03c14bac0f2", "288c43765cf9ef17eaf5fab1efd4227b19af0431f34c34e4c8d92f76c6fbb1d9", "fe464d91cc9940443880e689f0a6f79d51336d88a3eb2914875bcbec86141a30", "45ec0c10dfb3b25ec46c8670c194a6a34ac4eab4cf583102346e0a63dc6a75e9", "db77fe088cda8fd9d0289764662abd98c68e899957a969c708d31a94573fbf04", "8f2f2c5bdfa6fb4f783add4c0e7c4b5b7872fc3b93c6c0cadabd9e3f1f9902c0", "ac9130b1e68270a7028cd9071c5265d27ae52cec72a14361220ba1ba478d780d"},
	"LuaMenu/Config/BAR-KO/lobby.json":                                         {"c2723ca9dee50870a5f792e442128ebc3134f50f631b4b4f7210068b775b1389", "6d12fc8ced610b374cf9244b3d35d36d93df50d8b483f187cadc31a63148c7d5", "4bb98193f6627e24dfca489399b3a2faeb276c1343086ea4d5da08960b9b93b4", "5a4c7d24c818c73cdbefc59f635072a431a048703b59846f0ca7046b2d9c0f1f", "5bfc1d0773766a6bc5116400c8171fb0cce3aa88bf8b5fccf78315004c1d8f81"},
	"LuaMenu/widgets/chobby/utilities/stringUtilities.lua":                     {"fc6eabcbc3bc50cd5c15fc8fce70ce02f85723848eb21304e55963bda7c3f31c", "28a9f2f565e60c8302ba129ac202c737f44aa418cdfe2bf65425a5132063d6f6", "f98d6a6b79cfb2eb5b63ce3207b004dfb0e801e850ff8afdfd315a7e70c04d75", "114330a79eb7279b7b6b0000d4ddd9ae3f231c79c1eb690fabb1d47705cec4af", "478529bb1f5e3eab32cdf903bab24b620663573ff7d2ddf9b3637847a25c46a5", "514e5a28dc79ce096f076997d610a0b2e7b58e47835911f9f3eaabf846341a39", "b32e9de1583fd6172a5614769b78272250f5efa582e860546c94cca60d4cf4cb", "10bf6fcebcf660d9851233d7dfbb6f9354624ba0e32570420b202fadd10def2f", "e63647d8902bbc7ab3366121448b486c58a78a2148c688c8b4f658ea69fe1e5e"},
	"fonts/exo2/zz_bar_ko_NanumGothic.ttf":                                     {"76f45ef4a6bcff344c837c95a7dcc26e017e38b5846d5ae0cdcb5b86be2e2d31"},
	"language/en/zz_bar_ko.json":                                               {"d7f1b163917ed4e6cc2a25539736e6f2a99f372c1fbbe80819f820995b10659f", "c4b1e165faab2552bad1b2bece2b7ae7763919e6563289ee29f908addbe5d020", "93439cdc5b1b0bce21503640645bd9395c9fb157a34628a6afe4fd526dd11d18", "97fdc2cfb2d49ffab2e91c1eceac57aca96aea53c0ae9eef7dd9eec0479e02ac", "41642eaf43e8cd35d31fb10158848615ba69136b79628405cd065b468859ecfc", "8e3880bb5dc62969a074a977685e94f289d0b18a1b81e90f74c0b92af60cbe95", "754533ce5920e2c86b90efad95db859a28903e8b890cc29083ba224a740285de", "76c18940155bc166367afc2ea6a6cb348b21c4e6824a207b5b42d573d088abf2", "7085a710221389350127496be31adb4786914c8126344460e80d9ec0526c0c82", "b29807ffda330e98aadd4697730660b0d1bed3d566ea048bf219f382ecb0ccf6", "0d9ff86ae7c1c8209181175978b28172878008bae4804a4d5d03d39cf2e7d680", "0bf179d0c799fe2e9639f7e592dbd8b8d79c53f49ddf9257c0e0245c75b48922", "aad29930cb01d6dbe93e7d31ed86aa29447f4d3a5446619583de49821832210b", "fcbf318311f53d21f0e4b937dbb4b2fe976d7c2edab5573aa027c1ced8fbb94d"},
}
var launchers = []string{"Beyond-All-Reason.exe", "Beyond All Reason.exe", "BeyondAllReason.exe"}

type location struct{ launcher, data string }

func isDir(p string) bool   { s, e := os.Stat(p); return e == nil && s.IsDir() }
func regular(p string) bool { s, e := os.Lstat(p); return e == nil && s.Mode().IsRegular() }

func detect(dir string) (location, bool) {
	dir = filepath.Clean(dir)
	if strings.EqualFold(filepath.Base(dir), "data") {
		dir = filepath.Dir(dir)
	}
	data := filepath.Join(dir, "data")
	initialized := isDir(filepath.Join(data, "engine")) && (isDir(filepath.Join(data, "pool")) || isDir(filepath.Join(data, "packages")))
	packaged := regular(filepath.Join(dir, "resources", "app.asar")) && regular(filepath.Join(dir, "bin", "pr-downloader.exe"))
	// Leave the directory empty if an old Windows launcher installation needs migration.
	pendingMigration := !regular(filepath.Join(data, "springsettings.cfg")) && regular(filepath.Join(data, "..", "..", "data", "springsettings.cfg"))
	if (!initialized && !packaged) || pendingMigration {
		return location{}, false
	}
	for _, n := range launchers {
		p := filepath.Join(dir, n)
		if regular(p) {
			return location{p, data}, true
		}
	}
	return location{}, false
}
func autoFind() (location, bool) {
	for _, key := range []string{"LOCALAPPDATA", "ProgramFiles", "ProgramFiles(x86)"} {
		root := os.Getenv(key)
		if root == "" || !filepath.IsAbs(root) {
			continue
		}
		for _, parent := range []string{"Programs", ""} {
			for _, name := range launchers {
				if l, ok := detect(filepath.Join(root, parent, strings.TrimSuffix(name, ".exe"))); ok {
					return l, true
				}
			}
		}
	}
	return location{}, false
}
func bytesOf(a asset) []byte {
	if isRadio(a) {
		return pairedAudio(strings.TrimPrefix(a.source, "radio/"))
	}
	if a.source == "" {
		return nil
	}
	b, e := content.ReadFile("payload/" + a.source)
	if e != nil {
		panic(e)
	}
	return b
}

func writeNew(p string, b []byte) error {
	if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
		return e
	}
	f, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if e != nil {
		return e
	}
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e == nil {
		e = closeErr
	}
	if e != nil {
		e = errors.Join(e, os.Remove(p))
	}
	return e
}

type step struct {
	a             asset
	before, after []byte
}
type snapshot struct {
	files             []step
	installed, legacy bool
	repair            *step
	particleValue     string
	cfgErr            error
}

func readExisting(root string, a asset) ([]byte, error) {
	p := filepath.Clean(root)
	for _, part := range append([]string{""}, strings.Split(a.path, "/")...) {
		p = filepath.Join(p, part)
		st, err := os.Lstat(p)
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if st.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("연결 경로는 변경하지 않습니다.\n%s", p)
		}
		if p == filepath.Join(root, a.path) && (!st.Mode().IsRegular() || st.Size() > 12<<20) {
			return nil, fmt.Errorf("기존 파일을 확인할 수 없습니다.\n%s", p)
		}
	}
	return os.ReadFile(p)
}
func same(a, b []byte) bool { return (a == nil) == (b == nil) && bytes.Equal(a, b) }

// A non-nil, zero-length placeholder is reserved for a complete paired WAV.
// Missing files are nil. An empty existing file always fails validation below.
// Keep the real previous bytes for legacy clips so rollback restores them exactly.
var embeddedPair = []byte{}

func expand(a asset, data []byte) []byte {
	if data != nil && len(data) == 0 && isRadio(a) {
		return bytesOf(a)
	}
	return data
}
func scan(root string) (s snapshot, err error) {
	for _, a := range assets {
		var want []byte
		old, e := readExisting(root, a)
		if e != nil {
			return s, e
		}
		if isRadio(a) && old == nil {
			want = embeddedPair
		} else {
			want = bytesOf(a)
		}
		if old != nil {
			if same(old, want) {
				if isRadio(a) {
					want = embeddedPair
				}
				old = want // Share immutable bytes in the transaction snapshot.
			} else {
				h := fmt.Sprintf("%x", sha256.Sum256(old))
				found := knownGenerated(a, old)
				for _, known := range prior[a.path] {
					if h == known {
						found = true
						break
					}
				}
				if !found {
					return s, fmt.Errorf("직접 편집했거나 다른 패치가 만든 파일이 있어 중단했습니다.\n원본을 따로 보관한 뒤 다시 실행하세요.\n\n%s", filepath.Join(root, a.path))
				}
				s.legacy = true
			}
			s.installed = true
		}
		if isRadio(a) {
			want = embeddedPair
		}
		s.files = append(s.files, step{a, old, want})
	}

	// A fully installed 1.2 also has the same core language files.
	if s.installed {
		for _, x := range s.files {
			if x.before == nil && x.after != nil {
				s.legacy = true
				break
			}
		}
	}
	s.repair, s.particleValue, s.cfgErr = checkParticles(root)
	return s, nil
}
func replace(root string, x step) error {
	x.before = expand(x.a, x.before)
	x.after = expand(x.a, x.after)
	current, e := readExisting(root, x.a)
	if e != nil {
		return e
	}
	if !same(current, x.before) {
		return fmt.Errorf("파일이 바뀌어 작업을 중지했습니다.\n%s", x.a.path)
	}
	p := filepath.Join(root, x.a.path)
	if x.after == nil {
		return os.Remove(p)
	}
	if x.before == nil {
		return writeNew(p, x.after)
	}
	f, e := os.CreateTemp(filepath.Dir(p), ".bar-ko-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(x.after); e == nil {
		e = f.Sync()
	}
	if closeErr := f.Close(); e == nil {
		e = closeErr
	}
	if e != nil {
		return e
	}
	current, e = readExisting(root, x.a)
	if e != nil {
		return e
	}
	if !same(current, x.before) {
		return fmt.Errorf("작업 중 파일이 변경됐습니다.\n%s", x.a.path)
	}
	return os.Rename(f.Name(), p)
}

// The dialog offers repair separately. When skipped, do not read, back
// up or change the settings as part of the patch transaction.
func (s snapshot) forInstall(repair bool) snapshot {
	if !repair {
		s.cfgErr = nil
		s.repair = nil
	}
	return s
}

func syncFiles(root string, install bool, s snapshot) (err error) {
	if install {
		if s.cfgErr != nil {
			return s.cfgErr
		}
		if s.repair != nil {
			if err = backupSettings(root, *s.repair); err != nil {
				return err
			}
			s.files = append(s.files, *s.repair)
		}
	}
	changes := make([]step, 0, len(s.files))
	defer func() {
		if err == nil {
			return
		}
		for i := len(changes) - 1; i >= 0; i-- {
			x := changes[i]
			e := replace(root, step{x.a, x.after, x.before})
			if e != nil {
				err = errors.Join(err, fmt.Errorf("복구 중 오류  %w", e))
			}
		}
	}()
	for i := 0; i < len(s.files); i++ {
		idx := i
		if !install {
			idx = len(s.files) - 1 - i
		}
		x := s.files[idx]
		if !install {
			x.after = nil
		}
		if same(x.before, x.after) {
			continue
		}
		if err = replace(root, x); err != nil {
			return err
		}
		changes = append(changes, x)
	}
	for _, x := range s.files {
		a := x.a
		var want []byte
		if install {
			want = expand(a, x.after)
		}
		actual, e := readExisting(root, a)
		if e != nil {
			return e
		}
		if !same(actual, want) {
			return fmt.Errorf("파일 확인 실패\n%s", a.path)
		}
	}
	return nil
}
