package gui

import (
	"fmt"
	"image/color"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"

	baseui "github.com/smallnest/upgrade_poker/ui"
)

// ════════════════════════════════════════════════════════════════════════════
// 方案二：渲染实现
//
// 所有坐标均为物理像素。
// 字体按物理 DPI/字号创建，无低分辨率栅格化后放大的问题。
// 牌图从物理尺寸缓存直接绘制，不每帧缩放。
// ════════════════════════════════════════════════════════════════════════════

var (
	bgColor             = color.RGBA{0x16, 0x5f, 0x3b, 0xff}
	tableColor          = color.RGBA{0x0d, 0x4b, 0x2f, 0xff}
	cardFaceColor       = color.RGBA{0xf6, 0xf1, 0xe7, 0xff}
	cardBackColor       = color.RGBA{0x2c, 0x4f, 0x94, 0xff}
	outlineColor        = color.RGBA{0x22, 0x22, 0x22, 0xff}
	hiliteColor         = color.RGBA{0xff, 0xd6, 0x54, 0xff}
	trumpGroupColor     = color.RGBA{0x12, 0x25, 0x42, 0xb8}
	suitGroupColor      = color.RGBA{0x0d, 0x17, 0x22, 0x74}
	messageBgColor      = color.RGBA{0x0d, 0x17, 0x22, 0xdd}
	disabledColor       = color.RGBA{0x6b, 0x6b, 0x6b, 0xff}
	secondaryButtonFill = color.RGBA{0x85, 0x9f, 0xa3, 0xff}
)

// ----- 绘制辅助函数：基于 ScaleCtx 的几何绘制 -----------------------------

// resetFillRect 在游戏区域绘制填充矩形
func resetFillRect(screen *ebiten.Image, x, y, w, h int, clr color.Color) {
	vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), clr, false)
}

// resetStrokeRect 在游戏区域绘制描边矩形
func resetStrokeRect(screen *ebiten.Image, x, y, w, h int, strokeWidth float32, clr color.Color) {
	vector.StrokeRect(screen, float32(x), float32(y), float32(w), float32(h), strokeWidth, clr, false)
}

// physText 绘制文字到物理像素坐标
// 使用当前缩放上下文创建对应尺寸的临时字体面
func (g *GUI) physText(dst *ebiten.Image, s string, x, y int, clr color.Color) {
	fnt := NewFontFaceForScale(g.sc)
	if fnt == nil {
		fnt = uiFontFace()
	}
	text.Draw(dst, s, fnt, x, y, clr)
}

// physTextBadge 绘制带背景的 badge
func (g *GUI) physTextBadge(dst *ebiten.Image, s string, x, y, padX, padY int,
	fill color.Color, border color.Color, textColor color.Color) {

	charW := int(g.sc.FontSize() * 0.55)
	if charW < 4 {
		charW = 4
	}
	lineH := int(g.sc.FontSize() * 1.2)
	if lineH < 10 {
		lineH = 10
	}
	width := len([]rune(s))*charW + padX*2
	height := lineH + padY*2
	top := y - lineH/2 - padY
	resetFillRect(dst, x-padX, top, width, height, fill)
	resetStrokeRect(dst, x-padX, top, width, height, 1, border)
	g.physText(dst, s, x, y, textColor)
}

// southSlot 下方玩家牌槽位（物理坐标）
type southSlot struct {
	idx int
	x   int
	y   int
	w   int
	h   int
}

// ----- 右侧状态面板（原版纵列 Win32 风格）----------------------------------
//
// 白底硬边框、小格纵列分隔、红蓝强对比、无现代阴影
// 5 个状态格从上到下纵列排列在右侧面板内

func (g *GUI) drawInfoBar(screen *ebiten.Image, view baseui.TableView, selected map[int]bool) {
	_ = selected
	baseX, baseY := g.sc.PX(RefInfoBarX), g.sc.PX(RefInfoBarY)
	pad := g.sc.PXAbsolute(8)
	cellW := g.sc.PXAbsolute(RefInfoBarW) - pad*2
	cellH := g.sc.PXAbsolute(24)
	gap := g.sc.PXAbsolute(3)
	boxX := baseX + pad
	y := baseY + g.sc.PXAbsolute(4)

	whiteBg := color.RGBA{0xff, 0xff, 0xff, 0xff}
	blackBorder := color.RGBA{0x00, 0x00, 0x00, 0xff}
	redText := color.RGBA{0xcc, 0x00, 0x00, 0xff}
	blueText := color.RGBA{0x00, 0x00, 0xaa, 0xff}

	dealerText := shortStatusName(view.Dealer)
	if dealerText == "" {
		dealerText = "未定"
	}
	g.drawOldStatusBox(screen, boxX, y, cellW, cellH, "主家"+dealerText, redText, whiteBg, blackBorder)
	y += cellH + gap

	levelText := "本局" + view.DealerLevel
	g.drawOldStatusBox(screen, boxX, y, cellW, cellH, levelText, redText, whiteBg, blackBorder)
	y += cellH + gap

	myLevel := view.MyTeamLevel
	if myLevel == "" {
		myLevel = view.DealerLevel
	}
	enemyLevel := view.EnemyTeamLevel
	if enemyLevel == "" {
		enemyLevel = view.OpponentLevel
	}
	g.drawOldStatusBox(screen, boxX, y, cellW, cellH, "我方"+myLevel+" 敌"+enemyLevel, blueText, whiteBg, blackBorder)
	y += cellH + gap

	scoreText := fmt.Sprintf("%d分", view.NonDealerScore)
	g.drawOldStatusBox(screen, boxX, y, cellW, cellH, scoreText, redText, whiteBg, blackBorder)
}

// drawOldStatusBox 原版 Win32 风格状态格：白底、黑硬边框、无阴影
func (g *GUI) drawOldStatusBox(screen *ebiten.Image, x, y, w, h int,
	label string, textColor, fill, border color.Color) {

	resetFillRect(screen, x, y, w, h, fill)
	resetStrokeRect(screen, x, y, w, h, 1, border)

	textX := x + g.sc.PXAbsolute(5)
	textY := y + h/2 + int(g.sc.FontSize()*0.33)
	g.physText(screen, label, textX, textY, textColor)
}

func (g *GUI) drawBidderStatusCell(screen *ebiten.Image, x, y, w, h int,
	direction string, directionColor color.Color, suitSymbol string, suitColor color.Color, fill, border color.Color) {

	resetFillRect(screen, x, y, w, h, fill)
	resetStrokeRect(screen, x, y, w, h, 1, border)

	textX := x + g.sc.PXAbsolute(5)
	textY := y + h/2 + int(g.sc.FontSize()*0.33)
	g.physText(screen, direction, textX, textY, directionColor)

	if icon := suitIconImage(suitSymbol); icon != nil {
		iconSize := h - g.sc.PXAbsolute(6)
		if iconSize < g.sc.PXAbsolute(12) {
			iconSize = g.sc.PXAbsolute(12)
		}
		iconX := x + w - iconSize - g.sc.PXAbsolute(4)
		iconY := y + (h-iconSize)/2
		op := &ebiten.DrawImageOptions{}
		sw, sh := icon.Bounds().Dx(), icon.Bounds().Dy()
		op.GeoM.Scale(float64(iconSize)/float64(sw), float64(iconSize)/float64(sh))
		op.GeoM.Translate(float64(iconX), float64(iconY))
		screen.DrawImage(icon, op)
		return
	}

	g.physText(screen, suitSymbol, x+w-g.sc.PXAbsolute(18), textY, suitColor)
}

func suitIconImage(symbol string) *ebiten.Image {
	return SuitIcon(symbol)
}

func (g *GUI) drawLevelPairPhys(screen *ebiten.Image, x, y, w, h int,
	ourLevel, oppLevel string) {
	// Kept for backward compatibility; no longer used.
	// The new layout uses 5 vertical status boxes via drawInfoBar.
}

func (g *GUI) statusLine(view baseui.TableView, selected map[int]bool) string {
	switch view.Phase {
	case baseui.PhaseDealing:
		return "发牌中..."
	case baseui.PhaseBidding:
		if msg := strings.ReplaceAll(strings.TrimSpace(view.Message), "\n", " "); msg != "" {
			return msg
		}
		if len(view.BidChoices) == 0 {
			return "叫主阶段，等待玩家亮主..."
		}
		return "请选择亮主花色 / 反主 / B确认 P不亮"
	case baseui.PhaseDiscard:
		return fmt.Sprintf("请垫底牌（已选 %d/8） / Enter 扣底", len(selected))
	case baseui.PhasePlaying:
		if view.WaitingForHuman {
			hint := ""
			if view.CanHint {
				hint = " / H 提示"
			}
			return fmt.Sprintf("请你出牌（已选 %d 张）/ 双击或 Enter 出牌%s", len(selected), hint)
		}
		return "等待其他玩家出牌..."
	case baseui.PhaseWaitTrick:
		if view.TrickWinner != "" {
			return fmt.Sprintf("本轮 %s 赢得 %d 分", view.TrickWinner, view.TrickPoints)
		}
	}
	return strings.ReplaceAll(strings.TrimSpace(view.Message), "\n", " ")
}

// ----- 四方牌面 -----------------------------------------------------------

func (g *GUI) drawNorth(screen *ebiten.Image, view baseui.TableView) {
	pv := view.Players[2]
	table := g.tableOuterBounds()
	panelW, _ := g.seatLabelSize()
	labelX := table.X + table.W/2 - panelW/2
	labelY := table.Y + g.sc.PXAbsolute(4)
	g.drawSeatLabelPhys(screen, pv, labelX, labelY)
}

func (g *GUI) drawWest(screen *ebiten.Image, view baseui.TableView) {
	pv := view.Players[1]
	table := g.tableOuterBounds()
	_, panelH := g.verticalSeatLabelSize()
	panelX := table.X + g.sc.PXAbsolute(6)
	panelY := table.Y + table.H/2 - panelH/2
	g.drawSeatLabelVerticalPhys(screen, pv, panelX, panelY)
}

func (g *GUI) drawEast(screen *ebiten.Image, view baseui.TableView) {
	pv := view.Players[3]
	table := g.tableOuterBounds()
	panelW, panelH := g.verticalSeatLabelSize()
	panelX := table.X + table.W - panelW - g.sc.PXAbsolute(6)
	panelY := table.Y + table.H/2 - panelH/2
	g.drawSeatLabelVerticalPhys(screen, pv, panelX, panelY)
}

func (g *GUI) seatLabelSize() (int, int) {
	return g.sc.PXAbsolute(112), g.sc.PXAbsolute(44)
}

func (g *GUI) verticalSeatLabelSize() (int, int) {
	return g.sc.PXAbsolute(56), g.sc.PXAbsolute(112)
}

func seatTitleText(pv baseui.PlayerView) string {
	if pv.IsHuman {
		return "我方"
	}
	if pv.Position != "" {
		return shortStatusName(pv.Position)
	}
	return pv.Name
}

func seatIdentityText(pv baseui.PlayerView) string {
	if pv.IsHuman {
		return "玩家"
	}
	return "AI"
}

func seatBorderColorFor(pv baseui.PlayerView) color.RGBA {
	border := tintWithAlpha(panelBorderColor, 0xb4)
	if pv.IsHuman {
		border = seatHumanColor
	}
	if pv.IsDealer {
		border = seatDealerColor
	}
	if pv.IsBidder {
		border = seatBidderColor
	}
	if pv.IsThinking {
		border = seatThinkingColor
	}
	return border
}

func seatRoleChips(pv baseui.PlayerView) []struct {
	label string
	fill  color.RGBA
} {
	chips := []struct {
		label string
		fill  color.RGBA
	}{}
	if pv.IsDealer {
		chips = append(chips, struct {
			label string
			fill  color.RGBA
		}{"庄", tintWithAlpha(seatDealerColor, 0xf0)})
	}
	if pv.IsBidder {
		chips = append(chips, struct {
			label string
			fill  color.RGBA
		}{"主", tintWithAlpha(seatBidderColor, 0xf0)})
	}
	if pv.IsThinking {
		chips = append(chips, struct {
			label string
			fill  color.RGBA
		}{"思", tintWithAlpha(seatThinkingColor, 0xf0)})
	}
	return chips
}

func (g *GUI) drawSeatChip(screen *ebiten.Image, label string, x, y int, fill color.RGBA) int {
	w := g.textWidth(label) + g.sc.PXAbsolute(10)
	h := g.sc.PXAbsolute(15)
	drawRoundedPanel(screen, Rect{X: x, Y: y, W: w, H: h},
		g.sc.PXAbsolute(7), 1, fill, tintWithAlpha(color.RGBA{0xff, 0xff, 0xff, 0xff}, 0x70))
	g.physText(screen, label, x+g.sc.PXAbsolute(5), y+g.sc.PXAbsolute(11), color.RGBA{0x12, 0x12, 0x12, 0xff})
	return x + w + g.sc.PXAbsolute(4)
}

func (g *GUI) drawSeatAvatar(screen *ebiten.Image, avatar Rect, label string, fill, border color.RGBA) {
	drawRoundedPanel(screen, avatar, avatar.W/2, 1, fill, border)
	textX := avatar.X + (avatar.W-g.textWidth(label))/2
	textY := avatar.Y + avatar.H/2 + int(g.sc.FontSize()*0.36)
	g.physText(screen, label, textX, textY, color.RGBA{0x12, 0x12, 0x12, 0xff})
}

func (g *GUI) drawSeatLabelPhys(screen *ebiten.Image, pv baseui.PlayerView, x, y int) {
	panelW, panelH := g.seatLabelSize()
	border := seatBorderColorFor(pv)
	drawRoundedPanel(screen, Rect{X: x + g.sc.PXAbsolute(2), Y: y + g.sc.PXAbsolute(3), W: panelW, H: panelH},
		g.sc.PXAbsolute(14), 0, tintWithAlpha(color.RGBA{0x02, 0x04, 0x05, 0xff}, 0x80), tintWithAlpha(color.RGBA{}, 0))
	drawRoundedPanel(screen, Rect{X: x, Y: y, W: panelW, H: panelH},
		g.sc.PXAbsolute(14), 1, seatFillColor, border)

	avatarSize := g.sc.PXAbsolute(26)
	avatar := Rect{X: x + g.sc.PXAbsolute(7), Y: y + g.sc.PXAbsolute(8), W: avatarSize, H: avatarSize}
	avatarText := shortSeatTitle(seatTitleText(pv))
	g.drawSeatAvatar(screen, avatar, avatarText,
		tintWithAlpha(border, 0xd8), tintWithAlpha(color.RGBA{0xff, 0xff, 0xff, 0xff}, 0x80))

	title := seatTitleText(pv)
	g.physText(screen, title, x+g.sc.PXAbsolute(39), y+g.sc.PXAbsolute(15), color.White)
	g.physText(screen, seatIdentityText(pv), x+g.sc.PXAbsolute(39), y+g.sc.PXAbsolute(31), panelTextMutedColor)

	countText := fmt.Sprintf("%d张", pv.HandCount)
	countW := g.textWidth(countText) + g.sc.PXAbsolute(12)
	countRect := Rect{
		X: x + panelW - countW - g.sc.PXAbsolute(7),
		Y: y + g.sc.PXAbsolute(7),
		W: countW,
		H: g.sc.PXAbsolute(16),
	}
	drawRoundedPanel(screen, countRect, g.sc.PXAbsolute(8), 1, seatBadgeColor, tintWithAlpha(border, 0xb0))
	g.physText(screen, countText,
		countRect.X+g.sc.PXAbsolute(6),
		countRect.Y+g.sc.PXAbsolute(12),
		color.White)

	chipX := x + panelW - g.sc.PXAbsolute(8)
	for i := len(seatRoleChips(pv)) - 1; i >= 0; i-- {
		chip := seatRoleChips(pv)[i]
		chipW := g.textWidth(chip.label) + g.sc.PXAbsolute(10)
		chipX -= chipW
		g.drawSeatChip(screen, chip.label, chipX, y+panelH-g.sc.PXAbsolute(18), chip.fill)
		chipX -= g.sc.PXAbsolute(4)
	}
}

func (g *GUI) drawSeatLabelVerticalPhys(screen *ebiten.Image, pv baseui.PlayerView, x, y int) {
	panelW, panelH := g.verticalSeatLabelSize()
	border := seatBorderColorFor(pv)
	drawRoundedPanel(screen, Rect{X: x + g.sc.PXAbsolute(2), Y: y + g.sc.PXAbsolute(3), W: panelW, H: panelH},
		g.sc.PXAbsolute(16), 0, tintWithAlpha(color.RGBA{0x02, 0x04, 0x05, 0xff}, 0x80), tintWithAlpha(color.RGBA{}, 0))
	drawRoundedPanel(screen, Rect{X: x, Y: y, W: panelW, H: panelH},
		g.sc.PXAbsolute(16), 1, seatFillColor, border)

	avatarSize := g.sc.PXAbsolute(28)
	avatar := Rect{X: x + (panelW-avatarSize)/2, Y: y + g.sc.PXAbsolute(8), W: avatarSize, H: avatarSize}
	avatarText := shortSeatTitle(seatTitleText(pv))
	g.drawSeatAvatar(screen, avatar, avatarText,
		tintWithAlpha(border, 0xd8), tintWithAlpha(color.RGBA{0xff, 0xff, 0xff, 0xff}, 0x80))

	title := shortSeatTitle(seatTitleText(pv))
	g.physText(screen, title, x+(panelW-g.textWidth(title))/2, y+g.sc.PXAbsolute(52), color.White)
	identity := seatIdentityText(pv)
	g.physText(screen, identity, x+(panelW-g.textWidth(identity))/2, y+g.sc.PXAbsolute(67), panelTextMutedColor)

	countText := fmt.Sprintf("%d张", pv.HandCount)
	countW := minInt(panelW-g.sc.PXAbsolute(8), g.textWidth(countText)+g.sc.PXAbsolute(10))
	countRect := Rect{
		X: x + (panelW-countW)/2,
		Y: y + panelH - g.sc.PXAbsolute(20),
		W: countW,
		H: g.sc.PXAbsolute(16),
	}
	drawRoundedPanel(screen, countRect, g.sc.PXAbsolute(8), 1, seatBadgeColor, tintWithAlpha(border, 0xb0))
	g.physText(screen, countText,
		countRect.X+(countRect.W-g.textWidth(countText))/2,
		countRect.Y+g.sc.PXAbsolute(12),
		color.White)

	chips := seatRoleChips(pv)
	if len(chips) > 0 {
		totalW := 0
		for _, chip := range chips {
			totalW += g.textWidth(chip.label) + g.sc.PXAbsolute(10)
		}
		totalW += maxInt(0, len(chips)-1) * g.sc.PXAbsolute(3)
		chipX := x + (panelW-totalW)/2
		chipY := y + g.sc.PXAbsolute(70)
		for _, chip := range chips {
			chipX = g.drawSeatChip(screen, chip.label, chipX, chipY, chip.fill) - g.sc.PXAbsolute(1)
		}
	}
}

func shortSeatTitle(title string) string {
	for _, r := range title {
		return string(r)
	}
	return ""
}

func (g *GUI) drawCenter(screen *ebiten.Image, view baseui.TableView) {
	inner := g.tableInnerBounds()
	centerX := inner.X + inner.W/2
	centerY := inner.Y + inner.H/2
	gap := g.sc.PXAbsolute(18)

	anchors := []struct {
		key     string
		label   string
		centerX int
		y       int
	}{
		{view.Players[2].Position, "上家", centerX, centerY - g.sc.PXAbsolute(72)},
		{view.Players[1].Position, "左家", centerX - g.sc.PXAbsolute(114), centerY - g.sc.PXAbsolute(8)},
		{view.Players[3].Position, "右家", centerX + g.sc.PXAbsolute(114), centerY - g.sc.PXAbsolute(8)},
		{view.Players[0].Position, "我", centerX, centerY + g.sc.PXAbsolute(56)},
	}
	for _, anchor := range anchors {
		cards := view.CurrentTrick[anchor.key]
		if len(cards) > 0 {
			g.drawPlayAreaLabel(screen, anchor.label, anchor.centerX, anchor.y-g.sc.PXAbsolute(6))
		}
		g.drawCardRowCentered(screen, cards, anchor.centerX, anchor.y, gap)
	}
	g.drawBidReveals(screen, view, centerX, centerY)

	showBottom := len(view.BottomCards) > 0 &&
		(view.Phase == baseui.PhaseDiscard || view.Phase == baseui.PhaseHandResult)
	if showBottom {
		cardW, _ := g.sc.CardPhysSize()
		totalW := cardW
		if len(view.BottomCards) > 1 {
			totalW += (len(view.BottomCards) - 1) * g.sc.PXAbsolute(RefBottomGap)
		}
		trayY := centerY - g.sc.PXAbsolute(26)
		if view.Phase == baseui.PhaseHandResult {
			trayY = centerY + g.sc.PXAbsolute(42)
		}
		tray := Rect{
			X: centerX - totalW/2 - g.sc.PXAbsolute(16),
			Y: trayY,
			W: totalW + g.sc.PXAbsolute(32),
			H: g.sc.PXAbsolute(92),
		}
		drawRoundedPanel(screen, tray, g.sc.PXAbsolute(14), 1,
			tintWithAlpha(panelFillColor, 0xb8), tintWithAlpha(panelBorderColor, 0x7a))
		g.physText(screen, "底牌",
			tray.X+g.sc.PXAbsolute(12),
			tray.Y+g.sc.PXAbsolute(16),
			hiliteColor)
		g.drawCardRowCentered(screen, view.BottomCards, centerX, tray.Y+g.sc.PXAbsolute(24), g.sc.PXAbsolute(RefBottomGap))
	}
}

func (g *GUI) drawPlayAreaLabel(screen *ebiten.Image, label string, centerX, cardY int) {
	w := g.textWidth(label) + g.sc.PXAbsolute(12)
	h := g.sc.PXAbsolute(15)
	x := centerX - w/2
	y := cardY - h - g.sc.PXAbsolute(3)
	drawRoundedPanel(screen, Rect{X: x, Y: y, W: w, H: h},
		g.sc.PXAbsolute(7), 1, tintWithAlpha(panelMutedColor, 0xe8), tintWithAlpha(panelBorderColor, 0xa8))
	g.physText(screen, label, x+g.sc.PXAbsolute(6), y+g.sc.PXAbsolute(11), color.White)
}

func (g *GUI) drawBidReveals(screen *ebiten.Image, view baseui.TableView, centerX, centerY int) {
	if view.Phase != baseui.PhaseDealing && view.Phase != baseui.PhaseBidding {
		return
	}
	anchors := []struct {
		player  baseui.PlayerView
		centerX int
		y       int
	}{
		{view.Players[2], centerX, centerY - g.sc.PXAbsolute(72)},
		{view.Players[1], centerX - g.sc.PXAbsolute(114), centerY - g.sc.PXAbsolute(8)},
		{view.Players[3], centerX + g.sc.PXAbsolute(114), centerY - g.sc.PXAbsolute(8)},
		{view.Players[0], centerX, centerY + g.sc.PXAbsolute(56)},
	}
	for _, anchor := range anchors {
		if len(anchor.player.BidCards) == 0 {
			continue
		}
		g.drawBidRevealRow(screen, anchor.player, anchor.centerX, anchor.y)
	}
}

func (g *GUI) drawBidRevealRow(screen *ebiten.Image, player baseui.PlayerView, centerX, y int) {
	cardW, cardH := g.sc.CardPhysSize()
	gap := g.sc.PXAbsolute(18)
	totalW := cardW + gap*(len(player.BidCards)-1)
	panel := Rect{
		X: centerX - totalW/2 - g.sc.PXAbsolute(10),
		Y: y - g.sc.PXAbsolute(20),
		W: totalW + g.sc.PXAbsolute(20),
		H: cardH + g.sc.PXAbsolute(30),
	}
	border := tintWithAlpha(panelBorderColor, 0x9a)
	label := "亮主牌"
	if player.IsBidder {
		border = hiliteColor
		label = "当前主"
	}
	drawRoundedPanel(screen, panel, g.sc.PXAbsolute(12), 1,
		tintWithAlpha(panelFillColor, 0xc6), border)
	g.physText(screen, label,
		panel.X+g.sc.PXAbsolute(8),
		panel.Y+g.sc.PXAbsolute(14),
		hiliteColor)
	g.drawCardRowCentered(screen, player.BidCards, centerX, y, gap)
}

func (g *GUI) drawSouth(screen *ebiten.Image, view baseui.TableView, selected map[int]bool) {
	pv := view.Players[0]
	biddingRaise := map[int]bool{}
	if view.Phase == baseui.PhaseBidding {
		biddingRaise = g.biddingRaisedCards(view)
	}

	table := g.tableOuterBounds()
	g.drawSeatLabelPhys(screen, pv,
		table.X+g.sc.PXAbsolute(6),
		g.southControlsY())

	var slots []southSlot
	slots = g.southSlotsAdaptive(pv.HandCards, selected, biddingRaise, view.TrumpSuit)
	g.drawSouthGroupBackdrops(screen, pv.HandCards, slots, view.TrumpSuit)
	animTarget := southSlot{idx: -1}
	for _, slot := range slots {
		if view.DealAnimation.Active && slot.idx == view.DealAnimation.HandIndex {
			animTarget = slot
			continue
		}
		c := pv.HandCards[slot.idx]
		g.drawCardPhys(screen, slot.x, slot.y, c, selected[slot.idx] || biddingRaise[slot.idx], 1)
	}
	if view.DealAnimation.Active {
		g.drawDealAnimation(screen, view.DealAnimation, animTarget)
	}
	rects := make([]Rect, len(slots))
	for i, slot := range slots {
		rects[i] = Rect{X: slot.x, Y: slot.y, W: slot.w, H: slot.h}
	}
	g.st.mu.Lock()
	g.st.cardRects = rects
	g.st.mu.Unlock()
}

func (g *GUI) drawDealAnimation(screen *ebiten.Image, anim baseui.DealAnimationView, target southSlot) {
	cardW, cardH := g.sc.CardPhysSize()
	inner := g.tableInnerBounds()
	startX := inner.X + inner.W/2 - cardW/2
	startY := inner.Y + inner.H/2 - cardH/2
	endX, endY := startX, startY
	if target.idx >= 0 {
		endX = target.x
		endY = target.y
	}

	progress := anim.Progress
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}

	moveT := 0.0
	if progress > 0.30 {
		moveT = (progress - 0.30) / 0.70
	}
	moveT = moveT * moveT * (3 - 2*moveT)

	x := startX + int(float64(endX-startX)*moveT+0.5)
	y := startY + int(float64(endY-startY)*moveT+0.5)
	if progress <= 0.30 {
		glow := Rect{
			X: startX - g.sc.PXAbsolute(12),
			Y: startY - g.sc.PXAbsolute(12),
			W: cardW + g.sc.PXAbsolute(24),
			H: cardH + g.sc.PXAbsolute(24),
		}
		drawRoundedPanel(screen, glow, g.sc.PXAbsolute(16), 1,
			tintWithAlpha(panelFillColor, 0x70), tintWithAlpha(hiliteColor, 0x80))
	}
	g.drawCardPhys(screen, x, y, anim.Card, false, 1)
}

func (g *GUI) drawSeatTag(screen *ebiten.Image, label string, x, y int, fill, border color.RGBA) int {
	w := g.textWidth(label) + g.sc.PXAbsolute(12)
	h := g.sc.PXAbsolute(14)
	drawRoundedPanel(screen, Rect{X: x, Y: y, W: w, H: h},
		g.sc.PXAbsolute(6), 1, fill, border)
	g.physText(screen, label, x+g.sc.PXAbsolute(6), y+g.sc.PXAbsolute(10), color.White)
	return x + w + g.sc.PXAbsolute(4)
}

func (g *GUI) drawSeatPillTag(screen *ebiten.Image, label string, x, y int, fill, border color.RGBA) int {
	w := g.textWidth(label) + g.sc.PXAbsolute(10)
	h := g.sc.PXAbsolute(12)
	drawRoundedPanel(screen, Rect{X: x, Y: y, W: w, H: h},
		g.sc.PXAbsolute(5), 1, fill, border)
	g.physText(screen, label, x+g.sc.PXAbsolute(5), y+g.sc.PXAbsolute(9), color.White)
	return x + w + g.sc.PXAbsolute(3)
}

func (g *GUI) drawSeatTextTag(screen *ebiten.Image, label string, x, y int, clr color.Color) int {
	g.physText(screen, label, x, y+g.sc.PXAbsolute(9), clr)
	return x + g.textWidth(label) + g.sc.PXAbsolute(6)
}

func (g *GUI) drawSeatMiniTag(screen *ebiten.Image, label string, x, y int, fill, border color.RGBA) int {
	w := g.sc.PXAbsolute(15)
	h := g.sc.PXAbsolute(12)
	drawRoundedPanel(screen, Rect{X: x, Y: y, W: w, H: h},
		g.sc.PXAbsolute(5), 1, fill, border)
	textX := x + (w-g.textWidth(label))/2
	g.physText(screen, label, textX, y+g.sc.PXAbsolute(9), color.White)
	return x + w + g.sc.PXAbsolute(3)
}

func (g *GUI) southSlots(cards []baseui.CardView, selected map[int]bool,
	biddingRaise map[int]bool, trumpSuit string) []southSlot {

	order := g.suitRowOrder(cards, trumpSuit)
	suitIndices := map[string][]int{}
	for idx, c := range cards {
		key := effectiveSuit(c)
		suitIndices[key] = append(suitIndices[key], idx)
	}

	var ordered []int
	for _, suit := range order {
		ordered = append(ordered, suitIndices[suit]...)
	}
	if len(ordered) == 0 {
		return nil
	}

	withinSuitGap := g.sc.PXAbsolute(RefSouthHandGap)
	betweenSuitGap := g.sc.PXAbsolute(22) // was RefSouthHandGap + 8

	physCardW, _ := g.sc.CardPhysSize()

	// 计算总宽以居中
	totalWidth := physCardW
	for i := 1; i < len(ordered); i++ {
		gap := withinSuitGap
		if effectiveSuit(cards[ordered[i-1]]) != effectiveSuit(cards[ordered[i]]) {
			gap = betweenSuitGap
		}
		totalWidth += gap
	}

	tableRect := g.tableInnerBounds()
	tableX := tableRect.X
	tableW := tableRect.W
	startX := tableX + (tableW-totalWidth)/2
	southHandX := g.sc.PX(RefSouthHandX)
	if startX < southHandX {
		startX = southHandX
	} else if startX+totalWidth > tableX+tableW {
		startX = tableX + tableW - totalWidth
	}

	y := g.southHandY()
	_, physCardH := g.sc.CardPhysSize()

	var slots []southSlot
	for pos, idx := range ordered {
		var slotX int
		if pos == 0 {
			slotX = startX
		} else {
			gap := withinSuitGap
			if effectiveSuit(cards[ordered[pos-1]]) != effectiveSuit(cards[idx]) {
				gap = betweenSuitGap
			}
			slotX = slots[pos-1].x + gap
		}
		slotY := y
		if selected[idx] || biddingRaise[idx] {
			slotY -= g.sc.PXAbsolute(18)
		}
		slots = append(slots, southSlot{idx: idx, x: slotX, y: slotY,
			w: physCardW, h: physCardH})
	}

	sort.Slice(slots, func(i, j int) bool { return slots[i].idx < slots[j].idx })
	return slots
}

func effectiveSuit(c baseui.CardView) string {
	if c.EffectiveSuit != "" {
		return c.EffectiveSuit
	}
	return c.Suit
}

func (g *GUI) suitRowOrder(cards []baseui.CardView, trumpSuit string) []string {
	base := []string{}
	seen := map[string]bool{}
	push := func(s string) {
		if s == "" || seen[s] {
			return
		}
		seen[s] = true
		base = append(base, s)
	}
	for _, s := range []string{"方块", "梅花", "红心", "黑桃"} {
		if s != trumpSuit {
			push(s)
		}
	}
	push(trumpSuit)
	for _, c := range cards {
		key := c.EffectiveSuit
		if key == "" {
			key = c.Suit
		}
		push(key)
	}
	return base
}

func (g *GUI) drawSouthGroupBackdrops(screen *ebiten.Image,
	cards []baseui.CardView, slots []southSlot, trumpSuit string) {

	if len(slots) == 0 {
		return
	}
	bySuit := map[string][]southSlot{}
	for _, slot := range slots {
		key := cards[slot.idx].EffectiveSuit
		if key == "" {
			key = cards[slot.idx].Suit
		}
		bySuit[key] = append(bySuit[key], slot)
	}

	physCardW, _ := g.sc.CardPhysSize()
	for _, suit := range g.suitRowOrder(cards, trumpSuit) {
		group := bySuit[suit]
		if len(group) == 0 {
			continue
		}
		minX, maxX, y := group[0].x, group[0].x+physCardW, group[0].y
		for _, slot := range group[1:] {
			if slot.x < minX {
				minX = slot.x
			}
			if slot.x+physCardW > maxX {
				maxX = slot.x + physCardW
			}
			if slot.y < y {
				y = slot.y
			}
		}
		fill := suitGroupColor
		if suit == trumpSuit {
			fill = trumpGroupColor
		}

		// 背景条
		bgPadX := g.sc.PXAbsolute(4)
		bgPadW := g.sc.PXAbsolute(8)
		bgH := g.sc.PXAbsolute(22)
		bgY := y + g.sc.PXAbsolute(22)
		resetFillRect(screen, minX-bgPadX, bgY, maxX-minX+bgPadW, bgH, fill)
	}
}

func bidSuitSymbol(suit string, isTrump bool) string {
	if isTrump {
		return "主牌"
	}
	switch suit {
	case "黑桃":
		return "黑"
	case "红心":
		return "红"
	case "方块":
		return "方"
	case "梅花":
		return "梅"
	case "王":
		return "王"
	default:
		return suit
	}
}

// suitDisplaySymbol 将中文花色名转为显示用的花色符号
func suitDisplaySymbol(suit string) string {
	switch suit {
	case "黑桃":
		return "♠"
	case "红心":
		return "♥"
	case "方块":
		return "♦"
	case "梅花":
		return "♣"
	case "王":
		return "🃏"
	default:
		return suit
	}
}

func bidSuitToIconSymbol(suit string) string {
	switch suit {
	case "黑桃":
		return "♠"
	case "红心":
		return "♥"
	case "方块":
		return "♦"
	case "梅花":
		return "♣"
	default:
		return ""
	}
}

// ----- 菜单栏 -------------------------------------------------------------

func (g *GUI) drawMenuBar(screen *ebiten.Image, view baseui.TableView) {
	startEnabled := view.Phase == baseui.PhaseWelcome || view.Phase == baseui.PhaseGameOver || view.Phase == baseui.PhaseHandResult
	restartEnabled := view.Phase != baseui.PhaseWelcome

	titleRect := Rect{
		X: g.sc.PX(14),
		Y: g.sc.PX(12),
		W: g.sc.PXAbsolute(104),
		H: g.sc.PXAbsolute(24),
	}
	drawRoundedPanel(screen, titleRect, g.sc.PXAbsolute(12), 1,
		tintWithAlpha(panelFillColor, 0xe4), tintWithAlpha(panelBorderColor, 0x7a))
	g.physText(screen, "升级牌桌",
		titleRect.X+g.sc.PXAbsolute(12),
		titleRect.Y+g.sc.PXAbsolute(16),
		hiliteColor)

	g.drawTopMenuButton(screen, g.sc.PX(126), g.sc.PX(12),
		g.sc.PXAbsolute(84), g.sc.PXAbsolute(24),
		"开始游戏", baseui.UIAction{Type: baseui.ActionStart}, startEnabled)
	g.drawTopMenuButton(screen, g.sc.PX(218), g.sc.PX(12),
		g.sc.PXAbsolute(84), g.sc.PXAbsolute(24),
		"重新开始", baseui.UIAction{Type: baseui.ActionRestart}, restartEnabled)

	tip := "Enter确认  Esc清空  H提示"
	tipW := g.textWidth(tip) + g.sc.PXAbsolute(22)
	tipRect := Rect{
		X: g.sc.PX(RefWidth) - tipW - g.sc.PXAbsolute(14),
		Y: g.sc.PX(12),
		W: tipW,
		H: g.sc.PXAbsolute(24),
	}
	drawRoundedPanel(screen, tipRect, g.sc.PXAbsolute(12), 1,
		tintWithAlpha(panelFillColor, 0xcc), tintWithAlpha(statusRibbonBorder, 0x70))
	g.physText(screen, tip,
		tipRect.X+g.sc.PXAbsolute(12),
		tipRect.Y+g.sc.PXAbsolute(16),
		panelTextMutedColor)
}

func (g *GUI) drawTopMenuButton(screen *ebiten.Image, x, y, w, h int,
	label string, action baseui.UIAction, enabled bool) {

	fill := tintWithAlpha(panelMutedColor, 0xee)
	border := tintWithAlpha(panelBorderColor, 0x84)
	var textColor color.Color = color.White
	if !enabled {
		fill = tintWithAlpha(disabledColor, 0xf0)
		border = tintWithAlpha(color.RGBA{0x66, 0x66, 0x66, 0xff}, 0xa0)
		textColor = color.RGBA{0xdf, 0xdf, 0xdf, 0xff}
	}
	drawRoundedPanel(screen, Rect{X: x, Y: y, W: w, H: h},
		g.sc.PXAbsolute(10), 1, fill, border)

	textOffset := (w - g.textWidth(label)) / 2
	textY := y + h/2 + int(g.sc.FontSize()*0.3)
	g.physText(screen, label, x+textOffset, textY, textColor)

	g.st.mu.Lock()
	g.st.buttonRects = append(g.st.buttonRects, buttonRect{
		Rect:    Rect{X: x, Y: y, W: w, H: h},
		action:  action,
		enabled: enabled,
	})
	g.st.mu.Unlock()
}

// ----- 操作按钮 -----------------------------------------------------------

func (g *GUI) drawButtons(screen *ebiten.Image, view baseui.TableView, selected map[int]bool) {
	if view.Phase == baseui.PhaseWelcome && len(view.Buttons) > 0 {
		btn := view.Buttons[0]
		centerX := g.sc.PX(RefWidth/2) - g.sc.PXAbsolute(120)
		btnY := g.sc.PX(RefHeight/2) + g.sc.PXAbsolute(60)
		g.drawActionButtonPhys(screen, centerX, btnY,
			g.sc.PXAbsolute(240), g.sc.PXAbsolute(50),
			sanitizeButtonLabel(btn.Label), baseui.UIAction{Type: baseui.ActionType(btn.ID)},
			btn.Enabled, false)
		return
	}

	if view.Phase == baseui.PhaseBidding && len(view.BidChoices) > 0 {
		g.drawBidButtonsPhys(screen, view)
		return
	}

	btnW := g.sc.PXAbsolute(RefActionBtnW)
	btnH := g.sc.PXAbsolute(RefActionBtnH)
	gap := g.sc.PXAbsolute(12)

	if view.Phase == baseui.PhasePlaying && view.WaitingForHuman {
		btnY := g.southControlsY()
		totalW := btnW*3 + gap*2
		startX := g.sc.PX(RefWidth/2) - totalW/2
		hintLabel := "无提示"
		if view.CanHint {
			hintLabel = "提示"
		}
		playLabel := "先选牌"
		if len(selected) > 0 {
			playLabel = fmt.Sprintf("出牌 %d张", len(selected))
		}
		cancelLabel := "无选择"
		if len(selected) > 0 {
			cancelLabel = "取消选择"
		}
		g.drawActionButtonPhys(screen, startX, btnY, btnW, btnH,
			hintLabel, baseui.UIAction{Type: baseui.ActionHint}, view.CanHint, true)
		g.drawActionButtonPhys(screen, startX+btnW+gap, btnY, btnW, btnH,
			playLabel, baseui.UIAction{Type: baseui.ActionPlay}, len(selected) > 0, false)
		g.drawActionButtonPhys(screen, startX+(btnW+gap)*2, btnY, btnW, btnH,
			cancelLabel, baseui.UIAction{Type: baseui.ActionCancel}, len(selected) > 0, true)
	}

	if view.Phase == baseui.PhaseDiscard {
		btnY := g.southControlsY()
		totalW := btnW*2 + gap
		startX := g.sc.PX(RefWidth/2) - totalW/2
		discardLabel := fmt.Sprintf("扣底 %d/%d", len(selected), view.DiscardCount)
		cancelLabel := "无选择"
		if len(selected) > 0 {
			cancelLabel = "取消选择"
		}
		g.drawActionButtonPhys(screen, startX, btnY, btnW, btnH,
			discardLabel, baseui.UIAction{Type: baseui.ActionPlay},
			len(selected) == view.DiscardCount, false)
		g.drawActionButtonPhys(screen, startX+btnW+gap, btnY, btnW, btnH,
			cancelLabel, baseui.UIAction{Type: baseui.ActionCancel},
			len(selected) > 0, true)
	}

	// 通用按钮（从 view.Buttons）
	if len(view.Buttons) > 0 {
		btnY := g.sc.PX(RefActionBtnY)
		totalW := len(view.Buttons)*btnW + maxInt(0, len(view.Buttons)-1)*gap
		startX := g.sc.PX(RefWidth/2) - totalW/2
		for i, b := range view.Buttons {
			x := startX + i*(btnW+gap)
			g.drawActionButtonPhys(screen, x, btnY, btnW, btnH,
				sanitizeButtonLabel(b.Label),
				baseui.UIAction{Type: baseui.ActionType(b.ID)},
				b.Enabled, false)
		}
	}
}

func sanitizeButtonLabel(label string) string {
	label = strings.TrimSpace(label)
	if idx := strings.LastIndex(label, ":"); idx >= 0 && idx+1 < len(label) {
		return strings.TrimSuffix(strings.TrimSpace(label[idx+1:]), "]")
	}
	return strings.Trim(label, "[]")
}

func (g *GUI) drawActionButtonPhys(screen *ebiten.Image, x, y, w, h int,
	label string, action baseui.UIAction, enabled bool, secondary bool) {

	fill := color.RGBA{0xff, 0xc9, 0x38, 0xff}
	border := color.RGBA{0x8c, 0x58, 0x08, 0xff}
	var textColor color.Color = color.Black
	if secondary {
		fill = color.RGBA{0x2b, 0x5e, 0x69, 0xff}
		border = color.RGBA{0x7a, 0xb0, 0xb7, 0xff}
		textColor = color.White
	}
	if !enabled {
		fill = color.RGBA{0x3c, 0x42, 0x44, 0xff}
		border = color.RGBA{0x2b, 0x30, 0x32, 0xff}
		textColor = color.RGBA{0xbd, 0xc4, 0xc7, 0xff}
	}
	drawRoundedPanel(screen, Rect{X: x, Y: y + g.sc.PXAbsolute(2), W: w, H: h},
		g.sc.PXAbsolute(12), 0, tintWithAlpha(color.RGBA{0x05, 0x08, 0x0a, 0xff}, 0x80), tintWithAlpha(color.RGBA{}, 0))
	drawRoundedPanel(screen, Rect{X: x, Y: y, W: w, H: h},
		g.sc.PXAbsolute(12), 1, fill, border)

	textOffset := (w - g.textWidth(label)) / 2
	textY := y + h/2 + int(g.sc.FontSize()*0.3)
	g.physText(screen, label, x+textOffset, textY, textColor)

	g.st.mu.Lock()
	g.st.buttonRects = append(g.st.buttonRects, buttonRect{
		Rect:    Rect{X: x, Y: y, W: w, H: h},
		action:  action,
		enabled: enabled,
	})
	g.st.mu.Unlock()
}

// ----- 亮主面板 -----------------------------------------------------------

func (g *GUI) bidSuitButtons(view baseui.TableView) []baseui.BidChoice {
	choices := make([]baseui.BidChoice, 0, 4)
	seen := map[string]bool{}
	for _, suit := range []string{"黑桃", "红心", "方块", "梅花"} {
		best, ok := g.bestBidChoiceForSuit(view.BidChoices, suit)
		if !ok {
			continue
		}
		if seen[best.Suit] {
			continue
		}
		seen[best.Suit] = true
		choices = append(choices, best)
	}
	return choices
}

func (g *GUI) bidSpecialChoice(view baseui.TableView) (baseui.BidChoice, bool) {
	return g.bestBidChoiceForSuit(view.BidChoices, "王")
}

func (g *GUI) bestBidChoiceForSuit(choices []baseui.BidChoice, suit string) (baseui.BidChoice, bool) {
	var best baseui.BidChoice
	ok := false
	for _, choice := range choices {
		if choice.Suit != suit {
			continue
		}
		if !ok || bidPriority(choice.Type) > bidPriority(best.Type) {
			best = choice
			ok = true
		}
	}
	return best, ok
}

func bidPriority(kind string) int {
	switch kind {
	case "对王(无主)":
		return 5
	case "四张级牌":
		return 4
	case "三张级牌":
		return 3
	case "对级牌":
		return 2
	case "单张级牌":
		return 1
	default:
		return 0
	}
}

func bidChoiceShortLabel(kind string) string {
	switch kind {
	case "对王(无主)":
		return "对王"
	case "四张级牌":
		return "四张"
	case "三张级牌":
		return "三张"
	case "对级牌":
		return "对子"
	case "单张级牌":
		return "单张"
	default:
		return "—"
	}
}

func selectedBidDetail(view baseui.TableView, selectedKey string) string {
	if selectedKey == "" {
		return "请选择可亮花色"
	}
	for _, choice := range view.BidChoices {
		if choice.Type+"|"+choice.Suit == selectedKey {
			if choice.Suit == "王" {
				return "已选：无主 · " + choice.Type
			}
			return "已选：" + choice.Suit + " · " + choice.Type
		}
	}
	return "请选择可亮花色"
}

func (g *GUI) drawBidButtonsPhys(screen *ebiten.Image, view baseui.TableView) {
	panel := g.bidPanelRect()
	panelX, panelY := panel.X, panel.Y
	panelW, panelH := panel.W, panel.H

	drawRoundedPanel(screen, Rect{X: panelX, Y: panelY, W: panelW, H: panelH},
		g.sc.PXAbsolute(14), 1, tintWithAlpha(panelFillColor, 0xf2), panelBorderColor)

	titleX := panelX + g.sc.PXAbsolute(RefBidTitleX)
	titleY := panelY + g.sc.PXAbsolute(16)
	g.physText(screen, "亮主", titleX, titleY, hiliteColor)

	hintX := titleX + g.sc.PXAbsolute(34)
	g.physText(screen, "花色下方显示可亮强度", hintX, titleY, panelTextMutedColor)

	g.st.mu.RLock()
	selectedKey := g.st.selectedBidChoice
	g.st.mu.RUnlock()

	available := map[string]baseui.BidChoice{}
	for _, choice := range g.bidSuitButtons(view) {
		available[choice.Suit] = choice
	}
	order := []string{"黑桃", "红心", "梅花", "方块"}

	symSize := g.sc.PXAbsolute(24)
	symGap := g.sc.PXAbsolute(8)
	startX := panelX + g.sc.PXAbsolute(RefBidTitleX)
	y := panelY + g.sc.PXAbsolute(32)

	for i, suit := range order {
		choice, ok := available[suit]
		if !ok {
			choice = baseui.BidChoice{Type: "", Suit: suit}
		}
		x := startX + i*(symSize+symGap)
		selected := ok && choice.Type+"|"+choice.Suit == selectedKey
		g.drawBidSuitButtonPhys(screen, x, y, symSize, choice, selected, ok)
	}

	detail := selectedBidDetail(view, selectedKey)
	g.physText(screen, detail, titleX, panelY+g.sc.PXAbsolute(84), color.White)

	btnW := g.sc.PXAbsolute(68)
	btnH := g.sc.PXAbsolute(24)
	btnGap := g.sc.PXAbsolute(8)
	btnY := panelY + g.sc.PXAbsolute(98)
	type bidButtonSpec struct {
		label     string
		action    baseui.UIAction
		enabled   bool
		secondary bool
	}
	buttons := []bidButtonSpec{}
	if special, ok := g.bidSpecialChoice(view); ok {
		selected := special.Type+"|"+special.Suit == selectedKey
		buttons = append(buttons, bidButtonSpec{
			label: "无主",
			action: baseui.UIAction{Type: baseui.ActionSelectBid,
				BidType: special.Type, BidSuit: special.Suit},
			enabled:   true,
			secondary: !selected,
		})
	}
	buttons = append(buttons,
		bidButtonSpec{
			label:   map[bool]string{true: "继续", false: "先选"}[selectedKey != ""],
			action:  baseui.UIAction{Type: baseui.ActionConfirm},
			enabled: selectedKey != "",
		},
		bidButtonSpec{
			label:     "不亮",
			action:    baseui.UIAction{Type: baseui.ActionPass},
			enabled:   true,
			secondary: true,
		},
	)
	totalW := len(buttons)*btnW + maxInt(0, len(buttons)-1)*btnGap
	btnX := panelX + (panelW-totalW)/2
	for i, btn := range buttons {
		x := btnX + i*(btnW+btnGap)
		g.drawActionButtonPhys(screen, x, btnY, btnW, btnH,
			btn.label, btn.action, btn.enabled, btn.secondary)
	}
}

func (g *GUI) bidPanelRect() Rect {
	inner := g.tableInnerBounds()
	panelW := maxInt(g.sc.PXAbsolute(RefBidPanelW), g.sc.PXAbsolute(252))
	panelH := g.sc.PXAbsolute(130)
	panelX := inner.X + inner.W - panelW - g.sc.PXAbsolute(34)
	panelY := g.southControlsY() - panelH
	return Rect{X: panelX, Y: panelY, W: panelW, H: panelH}
}

func (g *GUI) drawBidSuitButtonPhys(screen *ebiten.Image, x, y, size int,
	choice baseui.BidChoice, selected bool, enabled bool) {

	fill := color.RGBA{0x4a, 0x53, 0x58, 0xff}
	stroke := color.RGBA{0x6f, 0x7a, 0x80, 0xff}
	if enabled {
		fill = color.RGBA{0xf2, 0xf1, 0xec, 0xff}
		stroke = color.RGBA{0xc2, 0xb7, 0x97, 0xff}
	}
	if selected {
		fill = color.RGBA{0x12, 0x5b, 0x74, 0xff}
		stroke = hiliteColor
	}
	drawRoundedPanel(screen, Rect{X: x, Y: y, W: size, H: size},
		g.sc.PXAbsolute(8), 1, fill, stroke)

	// 优先使用花色图标显示
	sym := bidSuitToIconSymbol(choice.Suit)
	if sym != "" {
		icon := SuitIcon(sym)
		if icon != nil {
			iconPad := g.sc.PXAbsolute(3)
			iconSize := size - iconPad*2
			if iconSize < 4 {
				iconSize = size
			}
			iconX := x + (size-iconSize)/2
			iconY := y + (size-iconSize)/2
			op := &ebiten.DrawImageOptions{}
			srcW := float64(icon.Bounds().Dx())
			srcH := float64(icon.Bounds().Dy())
			if srcW > 0 && srcH > 0 {
				op.GeoM.Scale(float64(iconSize)/srcW, float64(iconSize)/srcH)
			}
			op.GeoM.Translate(float64(iconX), float64(iconY))
			screen.DrawImage(icon, op)
		}
	} else {
		// 回退到文字
		symbol := choice.Suit
		if symbol == "" {
			symbol = "?"
		}
		textOffset := g.sc.PXAbsolute(10)
		textY := y + size/2 + int(g.sc.FontSize()*0.3)
		var textColor color.Color = color.RGBA{0x5a, 0x5a, 0x5a, 0xff}
		if selected {
			textColor = color.White
		}
		g.physText(screen, symbol, x+textOffset, textY, textColor)
	}

	label := bidChoiceShortLabel(choice.Type)
	labelColor := panelTextMutedColor
	if !enabled {
		labelColor = color.RGBA{0x8b, 0x8b, 0x8b, 0xff}
	}
	if selected {
		labelColor = hiliteColor
	}
	labelX := x + (size-g.textWidth(label))/2
	g.physText(screen, label, labelX, y+size+g.sc.PXAbsolute(12), labelColor)

	g.st.mu.Lock()
	g.st.buttonRects = append(g.st.buttonRects, buttonRect{
		Rect: Rect{X: x, Y: y, W: size, H: size},
		action: baseui.UIAction{Type: baseui.ActionSelectBid,
			BidType: choice.Type, BidSuit: choice.Suit},
		enabled: enabled,
	})
	g.st.mu.Unlock()
}

// ----- 覆盖层（欢迎/结算/消息提示）----------------------------------------

func (g *GUI) drawOverlay(screen *ebiten.Image, view baseui.TableView, selected map[int]bool) {
	if view.Phase == baseui.PhaseWelcome {
		return
	}

	if view.Phase == baseui.PhaseWaitTrick && view.TrickWinner != "" {
		g.drawTrickResultOverlay(screen, view)
		return
	}

	if view.Phase == baseui.PhaseHandResult {
		g.drawHandResultOverlay(screen, view)
		return
	}

	if view.Phase == baseui.PhaseDiscard {
		g.drawDiscardOverlay(screen, view, selected)
		return
	}

	if view.Phase == baseui.PhaseDealing {
		g.drawDealingOverlay(screen)
		return
	}

	if view.Message == "" {
		return
	}
	if view.Phase == baseui.PhaseBidding && len(view.Buttons) == 0 {
		return
	}
	g.drawMessageOverlay(screen, view)
}

func (g *GUI) drawWelcomeOverlay(screen *ebiten.Image, view baseui.TableView) {
	msgW := g.sc.PXAbsolute(480)
	msgH := g.sc.PXAbsolute(190)
	msgX := g.sc.PX(80)
	msgY := g.sc.PX(110)
	resetFillRect(screen, msgX, msgY, msgW, msgH, messageBgColor)
	resetStrokeRect(screen, msgX, msgY, msgW, msgH, 2, hiliteColor)

	title := "升级（拖拉机）纸牌游戏"
	subtitle := "四副牌 · 从2开始打 · 4人对战"
	fontSize := g.sc.FontSize()

	centerText := func(s string, y int) int {
		charW := int(fontSize * 0.55)
		if charW < 4 {
			charW = 4
		}
		return g.sc.PX(RefWidth/2) - (charW*len([]rune(s)))/2
	}

	titleY := msgY + g.sc.PXAbsolute(35)
	titleX := centerText(title, titleY)
	g.physText(screen, title, titleX, titleY,
		color.RGBA{0xff, 0xd6, 0x54, 0xff})

	subY := titleY + g.sc.PXAbsolute(30)
	subX := centerText(subtitle, subY)
	g.physText(screen, subtitle, subX, subY, color.White)

	hint := "点击左上角按钮开始游戏"
	hintY := subY + g.sc.PXAbsolute(75)
	hintX := centerText(hint, hintY)
	g.physText(screen, hint, hintX, hintY,
		color.RGBA{0xaa, 0xcc, 0xaa, 0xff})
}

func (g *GUI) drawTrickResultOverlay(screen *ebiten.Image, view baseui.TableView) {
	msgW := g.sc.PXAbsolute(304)
	msgH := g.sc.PXAbsolute(78)
	msgX := g.sc.PX(168)
	msgY := g.sc.PX(172)
	resetFillRect(screen, msgX, msgY, msgW, msgH, messageBgColor)
	resetStrokeRect(screen, msgX, msgY, msgW, msgH, 1, hiliteColor)

	winnerX := g.sc.PX(205)
	winnerY := msgY + g.sc.PXAbsolute(30)
	g.physText(screen, fmt.Sprintf("本轮赢家：%s", view.TrickWinner),
		winnerX, winnerY, color.White)

	scoreY := winnerY + g.sc.PXAbsolute(24)
	g.physText(screen, fmt.Sprintf("本轮得分：%d", view.TrickPoints),
		g.sc.PX(205), scoreY, hiliteColor)
}

func (g *GUI) drawHandResultOverlay(screen *ebiten.Image, view baseui.TableView) {
	msgW := g.sc.PXAbsolute(350)
	msgH := g.sc.PXAbsolute(132)
	msgX := g.sc.PX(150)
	msgY := g.sc.PX(148)
	resetFillRect(screen, msgX, msgY, msgW, msgH, messageBgColor)
	resetStrokeRect(screen, msgX, msgY, msgW, msgH, 2, hiliteColor)

	titleX := g.sc.PX(286)
	titleY := msgY + g.sc.PXAbsolute(28)
	g.physText(screen, "本局结算", titleX, titleY, hiliteColor)

	lines := strings.Split(view.Message, "\n")
	for i, line := range lines {
		g.physText(screen, line,
			g.sc.PX(176),
			msgY+g.sc.PXAbsolute(58)+i*g.sc.PXAbsolute(20),
			color.White)
	}
}

func (g *GUI) drawDiscardOverlay(screen *ebiten.Image, view baseui.TableView,
	selected map[int]bool) {

	msgW := g.sc.PXAbsolute(290)
	msgH := g.sc.PXAbsolute(38)
	msgX := g.sc.PX(176)
	msgY := g.sc.PX(84)
	resetFillRect(screen, msgX, msgY, msgW, msgH, messageBgColor)
	resetStrokeRect(screen, msgX, msgY, msgW, msgH, 1, hiliteColor)

	textX := g.sc.PX(205)
	textY := msgY + g.sc.PXAbsolute(24)
	g.physText(screen, fmt.Sprintf("请垫底牌（已选 %d/8）", len(selected)),
		textX, textY, color.White)
}

func (g *GUI) drawDealingOverlay(screen *ebiten.Image) {
	msgW := g.sc.PXAbsolute(224)
	msgH := g.sc.PXAbsolute(38)
	msgX := g.sc.PX(208)
	msgY := g.sc.PX(84)
	resetFillRect(screen, msgX, msgY, msgW, msgH, messageBgColor)
	resetStrokeRect(screen, msgX, msgY, msgW, msgH, 1, hiliteColor)

	g.physText(screen, "发牌中...",
		g.sc.PX(286), msgY+g.sc.PXAbsolute(24), color.White)
}

func (g *GUI) drawMessageOverlay(screen *ebiten.Image, view baseui.TableView) {
	msgW := g.sc.PXAbsolute(340)
	msgH := g.sc.PXAbsolute(80)
	msgX := g.sc.PX(150)
	msgY := g.sc.PX(170)
	resetFillRect(screen, msgX, msgY, msgW, msgH, messageBgColor)
	resetStrokeRect(screen, msgX, msgY, msgW, msgH, 1, hiliteColor)

	lines := strings.Split(view.Message, "\n")
	for i, line := range lines {
		g.physText(screen, line,
			g.sc.PX(170),
			msgY+g.sc.PXAbsolute(25)+i*g.sc.PXAbsolute(18),
			color.White)
	}
}

// ----- 扑克牌绘制（物理像素）----------------------------------------------

// drawCardPhys 绘制一张牌到物理像素坐标。
// 使用预缓存的物理尺寸牌图，不进行每帧缩放。
func (g *GUI) drawCardPhys(screen *ebiten.Image, x, y int, c baseui.CardView,
	selected bool, alpha float32) {
	physW, physH := g.sc.CardPhysSize()

	if IsImageLoaded() && c.FaceUp && c.RankNum > 0 {
		img := CardFaceImagePhys(c.SuitNum, c.RankNum, physW, physH)
		if img != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(x), float64(y))
			op.ColorScale.ScaleAlpha(alpha)
			screen.DrawImage(img, op)

			if selected {
				resetStrokeRect(screen, x-1, y-1, physW+2, physH+2, 3, hiliteColor)
			}
			return
		}
	}

	if IsImageLoaded() && !c.FaceUp {
		img := CardBackImagePhys(0, physW, physH)
		if img != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(x), float64(y))
			op.ColorScale.ScaleAlpha(alpha)
			screen.DrawImage(img, op)
			return
		}
	}

	// 降级：矢量绘制
	fill := cardFaceColor
	if !c.FaceUp {
		fill = cardBackColor
	}
	fill = withAlpha(fill, alpha)
	resetFillRect(screen, x, y, physW, physH, fill)

	if selected {
		resetStrokeRect(screen, x, y, physW, physH, 3, hiliteColor)
	}

	if !c.FaceUp {
		textX := x + physW/2 - g.sc.PXAbsolute(10)
		textY := y + physH - g.sc.PXAbsolute(20)
		g.physText(screen, "###", textX, textY, color.White)
		return
	}

	title := cardTitle(c)
	lines := []string{title}
	if c.Trump {
		lines = append(lines, "主")
	}
	sort.Strings(lines)
	for i, line := range lines {
		textX := x + g.sc.PXAbsolute(10)
		textY := y + g.sc.PXAbsolute(18) + i*g.sc.PXAbsolute(12)
		g.physText(screen, line, textX, textY,
			withAlpha(color.RGBA{0x00, 0x00, 0x00, 0xff}, alpha))
	}
}

func withAlpha(clr color.RGBA, alpha float32) color.RGBA {
	clr.A = uint8(float32(clr.A) * alpha)
	return clr
}

func cardTitle(c baseui.CardView) string {
	if c.Rank != "" && c.Suit != "" {
		return c.Suit + c.Rank
	}
	return c.Label
}

// ----- 保留方法（方案二迁移）----------------------------------------------

func (g *GUI) ensureBidSelectionLocked() {
	if len(g.st.view.BidChoices) == 0 {
		g.st.selectedBidType = ""
		g.st.selectedBidSuit = ""
		g.st.selectedBidChoice = ""
		return
	}
	for _, choice := range g.st.view.BidChoices {
		if choice.Type+"|"+choice.Suit == g.st.selectedBidChoice {
			return
		}
	}
	for _, choice := range g.st.view.BidChoices {
		if choice.Suit == g.st.selectedBidSuit && choice.Type == g.st.selectedBidType {
			g.st.selectedBidChoice = choice.Type + "|" + choice.Suit
			return
		}
	}
	preferred := g.bidSuitButtons(g.st.view)
	if len(preferred) == 0 {
		if special, ok := g.bidSpecialChoice(g.st.view); ok {
			g.st.selectedBidType = special.Type
			g.st.selectedBidSuit = special.Suit
			g.st.selectedBidChoice = special.Type + "|" + special.Suit
		}
		return
	}
	choice := preferred[0]
	g.st.selectedBidType = choice.Type
	g.st.selectedBidSuit = choice.Suit
	g.st.selectedBidChoice = choice.Type + "|" + choice.Suit
}

func (g *GUI) biddingRaisedCards(view baseui.TableView) map[int]bool {
	result := map[int]bool{}
	g.st.mu.RLock()
	suit := g.st.selectedBidSuit
	g.st.mu.RUnlock()
	if suit == "" || len(view.Players) == 0 {
		return result
	}
	for idx, c := range view.Players[0].HandCards {
		if c.Rank == view.DealerLevel && c.Suit == suit {
			result[idx] = true
		}
	}
	return result
}

// drawStatusCellWithIcon 绘制带图标的状态格（图标居左，文字居右，或反之）
// 适用于花色单元格：将 Unicode 花色字符替换为图标
func (g *GUI) drawStatusCellWithIcon(screen *ebiten.Image, x, y, w, h int,
	label string, textColor, fill, border color.Color, icon *ebiten.Image) {

	resetFillRect(screen, x, y, w, h, fill)
	resetStrokeRect(screen, x, y, w, h, 1, border)

	if icon != nil {
		// 绘制图标：左侧居中
		iconPad := g.sc.PXAbsolute(4)
		iconW := g.sc.PXAbsolute(20) // 缩放图标到合理尺寸
		iconH := g.sc.PXAbsolute(20)
		if iconW > w-iconPad*2 {
			iconW = w - iconPad*2
		}
		if iconH > h {
			iconH = h
		}
		iconX := x + iconPad
		iconY := y + (h-iconH)/2

		// 缩放图标并定位
		op := &ebiten.DrawImageOptions{}
		srcW := float64(icon.Bounds().Dx())
		srcH := float64(icon.Bounds().Dy())
		op.GeoM.Scale(float64(iconW)/srcW, float64(iconH)/srcH)
		op.GeoM.Translate(float64(iconX), float64(iconY))
		screen.DrawImage(icon, op)
	} else {
		// 无条件绘制底色时，用文字回退
		textX := x + g.sc.PXAbsolute(5)
		textY := y + h/2 + int(g.sc.FontSize()*0.33)
		g.physText(screen, label, textX, textY, textColor)
	}
}

// drawSuitStatusCell 花色状态格：优先绘制图标，回退到文字
func (g *GUI) drawSuitStatusCell(screen *ebiten.Image, x, y, w, h int,
	suitSymbol string, textColor, fill, border color.Color) {

	resetFillRect(screen, x, y, w, h, fill)
	resetStrokeRect(screen, x, y, w, h, 1, border)

	// 尝试加载花色图标
	icon := SuitIcon(suitSymbol)
	if icon != nil {
		// 图标居中绘制
		iconSize := g.sc.PXAbsolute(22)
		if iconSize > h-4 {
			iconSize = h - 4
		}
		if iconSize > w-8 {
			iconSize = w - 8
		}
		iconX := x + (w-iconSize)/2
		iconY := y + (h-iconSize)/2

		op := &ebiten.DrawImageOptions{}
		srcW := float64(icon.Bounds().Dx())
		srcH := float64(icon.Bounds().Dy())
		op.GeoM.Scale(float64(iconSize)/srcW, float64(iconSize)/srcH)
		op.GeoM.Translate(float64(iconX), float64(iconY))
		screen.DrawImage(icon, op)
	} else {
		// 回退到文字
		textX := x + g.sc.PXAbsolute(5)
		textY := y + h/2 + int(g.sc.FontSize()*0.33)
		g.physText(screen, suitSymbol, textX, textY, textColor)
	}
}
