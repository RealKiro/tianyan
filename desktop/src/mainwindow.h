// 极域 2026 布局的教师端主窗口：标题/菜单/两排功能图标/左侧八项/学生区/控制中心。
#pragma once

#include <QMainWindow>
#include <QUrl>
#include <QVector>

#include "apiclient.h"

class QAction;
class QActionGroup;
class QComboBox;
class QDockWidget;
class QLabel;
class QLineEdit;
class QStackedWidget;
class QTimer;
class ExamPage;
class FilesPage;
class PolicyPage;
class ReportPage;
class StudentGrid;
class VolumeSlider;
class WhiteboardPage;
class RemoteView;

class MainWindow : public QMainWindow {
    Q_OBJECT

public:
    explicit MainWindow(const QUrl &base, QWidget *parent = nullptr);

private:
    void buildMenus();
    void buildToolbar();
    void buildSidebar();
    void buildPages();
    void buildControlCenter();
    void buildStatusBar();

    void applyFilter();
    void refreshViews();
    void updateTitle();
    void updateStatus();
    void showToast(const QString &text);

    void toggleDemo(bool on);
    void startStudentDemo();
    void sendChatDialog();
    void sendPower(const QString &action);
    void sendCmd(const QJsonObject &cmd);

    void toggleCinema();
    void openRemoteCommandDialog();
    void openRemoteSettingsDialog();
    void sendAudioBroadcast(bool on);
    void startRemoteControl();
    void onFullFrame(const QString &id);

    QIcon glyphIcon(const QString &glyph, const QColor &color);

    ApiClient *m_api = nullptr;

    QStackedWidget *m_stack = nullptr;
    StudentGrid *m_grid = nullptr;
    FilesPage *m_filesDist = nullptr;
    FilesPage *m_filesRecv = nullptr;
    FilesPage *m_filesShare = nullptr;
    PolicyPage *m_policy = nullptr;
    ReportPage *m_report = nullptr;
    ExamPage *m_exam = nullptr;
    WhiteboardPage *m_board = nullptr;

    QDockWidget *m_dock = nullptr;
    VolumeSlider *m_volume = nullptr;
    QTimer *m_volumeTimer = nullptr;

    QComboBox *m_groupBox = nullptr;
    QComboBox *m_sortBox = nullptr;
    QLineEdit *m_search = nullptr;
    QAction *m_demoAction = nullptr;
    QAction *m_cinemaAction = nullptr;
    QAction *m_audioAction = nullptr;
    QActionGroup *m_sideGroup = nullptr;
    RemoteView *m_remote = nullptr; // active remote-control window (owned)

    QLabel *m_lblConn = nullptr;
    QLabel *m_lblCount = nullptr;
    QLabel *m_lblNet = nullptr;
    QLabel *m_lblVer = nullptr;

    QVector<Student> m_roster;
    QStringList m_groups;
};
