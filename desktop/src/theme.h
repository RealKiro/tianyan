// 极域风格视觉常量与全局样式表。
#pragma once

#include <QColor>
#include <QString>

namespace theme {

inline const QColor Blue{22, 119, 232};
inline const QColor BlueDark{15, 92, 186};
inline const QColor BlueSoft{228, 240, 252};
inline const QColor Panel{246, 248, 251};
inline const QColor Card{255, 255, 255};
inline const QColor Line{214, 220, 228};
inline const QColor Text{32, 38, 48};
inline const QColor TextSub{110, 118, 130};
inline const QColor Green{38, 176, 92};
inline const QColor Red{226, 68, 68};
inline const QColor Amber{230, 160, 40};

// 全局样式：紧凑、浅底、蓝主色，尽量贴近极域 2026 的信息密度。
inline QString styleSheet()
{
    return QStringLiteral(R"QSS(
* { font-family: "Microsoft YaHei UI", "PingFang SC", "Noto Sans CJK SC", sans-serif;
    font-size: 12px; color: #202630; }

QMainWindow, QWidget#Central { background: #F6F8FB; }

QMenuBar { background: #FFFFFF; border-bottom: 1px solid #D6DCE4; padding: 1px 6px; }
QMenuBar::item { padding: 3px 10px; background: transparent; }
QMenuBar::item:selected { background: #E4F0FC; border-radius: 3px; }
QMenu { background: #FFFFFF; border: 1px solid #D6DCE4; padding: 4px; }
QMenu::item { padding: 5px 26px 5px 22px; border-radius: 3px; }
QMenu::item:selected { background: #E4F0FC; color: #1677E8; }

QToolBar#TopToolbar { background: #F6F8FB; border: none; border-bottom: 1px solid #D6DCE4;
    padding: 4px 6px; spacing: 2px; }
QToolBar#TopToolbar QToolButton {
    min-width: 62px; min-height: 52px; padding: 4px 2px 3px 2px;
    border: 1px solid transparent; border-radius: 6px;
    color: #202630; font-size: 10px; }
QToolBar#TopToolbar QToolButton:hover { background: #EEF2F8; border-color: #E2E8F0; }
QToolBar#TopToolbar QToolButton:pressed, QToolBar#TopToolbar QToolButton:checked {
    background: #E4F0FC; border-color: #BBD8F8; color: #1677E8; }

QToolBar#SideBar { background: #F6F8FB; border: none; border-right: 1px solid #D6DCE4;
    padding: 4px 3px; spacing: 2px; }
QToolBar#SideBar QToolButton {
    min-width: 56px; min-height: 52px; border: 1px solid transparent; border-radius: 6px;
    color: #6E7682; font-size: 9px; }
QToolBar#SideBar QToolButton:hover { background: #ECF0F6; }
QToolBar#SideBar QToolButton:checked { background: #E4F0FC; color: #1677E8;
    border-color: #BBD8F8; font-weight: 600; }

QTabWidget::pane { border: none; background: #FFFFFF; }
QTabBar::tab { padding: 6px 14px; background: #F0F3F7; border: 1px solid #D6DCE4;
    border-bottom: none; border-top-left-radius: 4px; border-top-right-radius: 4px; margin-right: 2px; }
QTabBar::tab:selected { background: #FFFFFF; color: #1677E8; font-weight: 600; }

QLineEdit, QComboBox, QSpinBox {
    background: #FFFFFF; border: 1px solid #D6DCE4; border-radius: 4px;
    padding: 3px 8px; min-height: 22px; }
QLineEdit:focus, QComboBox:focus { border-color: #1677E8; }

QPushButton {
    background: #F4F6FA; border: 1px solid #D6DCE4; border-radius: 4px;
    padding: 4px 12px; min-height: 22px; }
QPushButton:hover { background: #E9EEF6; }
QPushButton:default, QPushButton[primary="true"] {
    background: #1677E8; border-color: #1677E8; color: #FFFFFF; font-weight: 600; }
QPushButton:default:hover, QPushButton[primary="true"]:hover { background: #0F5CBA; }
QPushButton:disabled { color: #A8B0BC; background: #F2F4F7; }

QTableWidget { background: #FFFFFF; border: 1px solid #D6DCE4; gridline-color: #EDF1F6;
    selection-background-color: #E4F0FC; selection-color: #202630; }
QHeaderView::section { background: #F6F8FB; border: none; border-bottom: 1px solid #D6DCE4;
    padding: 5px 8px; color: #6E7682; font-weight: 600; }

QScrollBar:vertical { background: transparent; width: 10px; margin: 0; }
QScrollBar:horizontal { background: transparent; height: 10px; margin: 0; }
QScrollBar::handle { background: #C6CEDA; border-radius: 5px; min-height: 24px; min-width: 24px; }
QScrollBar::handle:hover { background: #AEB8C6; }
QScrollBar::add-line, QScrollBar::sub-line { height: 0; width: 0; }
QScrollBar::add-page, QScrollBar::sub-page { background: transparent; }

QDockWidget { titlebar-close-icon: none; titlebar-normal-icon: none; }
QDockWidget::title { background: #FFFFFF; border-bottom: 1px solid #D6DCE4;
    padding: 9px 12px; font-weight: 600; font-size: 13px; }

QStatusBar { background: #F0F3F7; border-top: 1px solid #D6DCE4; }
QStatusBar QLabel { color: #6E7682; padding: 0 6px; }

QFrame#Card { background: #FFFFFF; border: 1px solid #D6DCE4; border-radius: 6px; }
QFrame#Card[selected="true"] { border: 2px solid #1677E8; background: #FAFCFF; }
QLabel#CardName { font-size: 11px; font-weight: 600; }
QLabel#Hint { color: #6E7682; }
QLabel#SectionTitle { font-size: 13px; font-weight: 600; }
)QSS");
}

} // namespace theme
