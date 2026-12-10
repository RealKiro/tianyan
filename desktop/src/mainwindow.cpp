#include "mainwindow.h"
#include "remoteview.h"

#include <QAction>
#include <QActionGroup>
#include <QApplication>
#include <QComboBox>
#include <QDesktopServices>
#include <QDockWidget>
#include <QFont>
#include <QFrame>
#include <QHBoxLayout>
#include <QIcon>
#include <QSignalBlocker>
#include <QSlider>
#include <QInputDialog>
#include <QJsonArray>
#include <QJsonObject>
#include <QLabel>
#include <QLineEdit>
#include <QMenu>
#include <QMenuBar>
#include <QMessageBox>
#include <QPainter>
#include <QPixmap>
#include <QPushButton>
#include <QStackedWidget>
#include <QStatusBar>
#include <QTimer>
#include <QToolBar>
#include <QToolButton>
#include <QUrl>
#include <QVBoxLayout>

#include <algorithm>
#include <functional>

#include "pages.h"
#include "studentgrid.h"
#include "theme.h"
#include "volumeslider.h"

namespace {

// 侧栏索引与页面顺序一一对应，避免两处硬编码错位。
enum Page {
    PageStudents = 0,
    PageFileDist,
    PageFileRecv,
    PageFileShare,
    PagePolicy,
    PageReport,
    PageExam,
    PageBoard,
};

QJsonObject obj(const QString &key, const QJsonObject &value)
{
    return QJsonObject{{key, value}};
}

QLabel *filterLabel(const QString &text, QWidget *parent)
{
    auto *l = new QLabel(text, parent);
    l->setStyleSheet(QStringLiteral("color:#6E7682;"));
    return l;
}

} // namespace

MainWindow::MainWindow(const QUrl &base, QWidget *parent)
    : QMainWindow(parent)
{
    setWindowTitle(QStringLiteral("天眼电子教室"));
    resize(1380, 830);
    setMinimumSize(1120, 680);

    m_api = new ApiClient(base, this);

    buildPages();
    setCentralWidget(m_stack);
    buildMenus();
    buildToolbar();
    buildSidebar();
    buildControlCenter();
    buildStatusBar();

    connect(m_api, &ApiClient::rosterUpdated, this, &MainWindow::refreshViews);
    connect(m_api, &ApiClient::thumbUpdated, this, [this](const QString &id) {
        m_grid->setThumb(id, m_api->thumb(id));
    });
    connect(m_api, &ApiClient::fullFrameUpdated, this, &MainWindow::onFullFrame);
    connect(m_api, &ApiClient::infoUpdated, this, [this] {
        updateTitle();
        updateStatus();
        m_filesDist->refreshTargets();
        m_filesRecv->refreshTargets();
        m_filesShare->refreshTargets();
    });
    connect(m_api, &ApiClient::eventText, this, &MainWindow::showToast);
    connect(m_api, &ApiClient::uploadFinished, this, [this](bool, const QString &msg) {
        showToast(msg);
    });
    connect(m_api, &ApiClient::connectionChanged, this, [this](bool up) {
        updateStatus();
        showToast(up ? QStringLiteral("已连接课堂服务") : QStringLiteral("课堂服务连接断开，正在重连…"));
    });
    connect(m_api, &ApiClient::demoChanged, this, [this](bool active, const QString &source) {
        if (m_demoAction)
            m_demoAction->setChecked(active);
        showToast(active ? QStringLiteral("屏幕广播进行中：%1").arg(source)
                         : QStringLiteral("屏幕广播已结束"));
    });

    connect(m_grid, &StudentGrid::cardClicked, this, [this](const QString &id) {
        m_api->toggleSelected(id);
    });

    if (m_volumeTimer) {
        m_volumeTimer->setSingleShot(true);
        connect(m_volumeTimer, &QTimer::timeout, this, [this] {
            if (m_volume)
                m_api->sendVolume(m_volume->value());
        });
    }
    connect(m_volume, &QSlider::valueChanged, this, [this](int) {
        if (m_volumeTimer)
            m_volumeTimer->start(140);
    });

    m_api->start();
    updateStatus();
}

// ---------- pages ----------

void MainWindow::buildPages()
{
    m_stack = new QStackedWidget(this);
    m_stack->setObjectName(QStringLiteral("Central"));

    // 0 学生列表：筛选条 + 缩略图网格
    auto *students = new QWidget(m_stack);
    auto *sl = new QVBoxLayout(students);
    sl->setContentsMargins(0, 0, 0, 0);
    sl->setSpacing(0);

    auto *bar = new QWidget(students);
    bar->setStyleSheet(QStringLiteral("background:#FFFFFF;border-bottom:1px solid #D6DCE4;"));
    auto *bl = new QHBoxLayout(bar);
    bl->setContentsMargins(10, 6, 10, 6);
    bl->setSpacing(8);

    m_groupBox = new QComboBox(bar);
    m_groupBox->addItem(QStringLiteral("所有成员"));
    m_groupBox->setMinimumWidth(120);
    bl->addWidget(m_groupBox);

    m_search = new QLineEdit(bar);
    m_search->setPlaceholderText(QStringLiteral("搜索姓名 / IP / 编号"));
    m_search->setClearButtonEnabled(true);
    m_search->setMinimumWidth(200);
    bl->addWidget(m_search, 1);

    m_sortBox = new QComboBox(bar);
    m_sortBox->addItems({QStringLiteral("按名称"), QStringLiteral("按 IP"), QStringLiteral("按编号")});
    bl->addWidget(m_sortBox);

    auto *all = new QPushButton(QStringLiteral("全选"), bar);
    connect(all, &QPushButton::clicked, this, [this] {
        m_api->selectAll(m_api->selected().size() != m_api->roster().size());
        refreshViews();
    });
    bl->addWidget(all);

    sl->addWidget(bar);

    m_grid = new StudentGrid(students);
    sl->addWidget(m_grid, 1);

    connect(m_search, &QLineEdit::textChanged, this, &MainWindow::applyFilter);
    connect(m_groupBox, QOverload<int>::of(&QComboBox::currentIndexChanged), this, &MainWindow::applyFilter);
    connect(m_sortBox, QOverload<int>::of(&QComboBox::currentIndexChanged), this, &MainWindow::applyFilter);

    m_stack->addWidget(students); // 0

    m_filesDist = new FilesPage(m_api, FilesPage::Distribute, m_stack);
    m_stack->addWidget(m_filesDist); // 1
    m_filesRecv = new FilesPage(m_api, FilesPage::Collect, m_stack);
    m_stack->addWidget(m_filesRecv); // 2
    m_filesShare = new FilesPage(m_api, FilesPage::Share, m_stack);
    m_stack->addWidget(m_filesShare); // 3

    m_policy = new PolicyPage(m_api, m_stack);
    m_stack->addWidget(m_policy); // 4

    m_report = new ReportPage(m_api, m_stack);
    m_stack->addWidget(m_report); // 5

    m_exam = new ExamPage(m_api, m_stack);
    m_stack->addWidget(m_exam); // 6

    m_board = new WhiteboardPage(m_api, m_stack);
    m_stack->addWidget(m_board); // 7
}

// ---------- menus ----------

void MainWindow::buildMenus()
{
    auto *file = menuBar()->addMenu(QStringLiteral("文件(F)"));
    file->addAction(QStringLiteral("打开数据目录"), this, [this] {
        if (!m_api->info().dataDir.isEmpty())
            QDesktopServices::openUrl(QUrl::fromLocalFile(m_api->info().dataDir));
    });
    file->addSeparator();
    file->addAction(QStringLiteral("退出"), this, &QWidget::close);

    auto *view = menuBar()->addMenu(QStringLiteral("视图(V)"));
    view->addAction(QStringLiteral("显示/隐藏控制中心"), this, [this] {
        m_dock->setVisible(!m_dock->isVisible());
    });
    view->addAction(QStringLiteral("全选学生"), this, [this] {
        m_api->selectAll(true);
        refreshViews();
    });
    view->addAction(QStringLiteral("取消选择"), this, [this] {
        m_api->clearSelection();
        refreshViews();
    });

    auto *remote = menuBar()->addMenu(QStringLiteral("远程(R)"));
    remote->addAction(QStringLiteral("屏幕广播"), this, [this] { toggleDemo(true); });
    remote->addAction(QStringLiteral("结束广播"), this, [this] { toggleDemo(false); });
    remote->addAction(QStringLiteral("学生演示"), this, &MainWindow::startStudentDemo);
    remote->addSeparator();
    remote->addAction(QStringLiteral("监督控制（全屏遥控）"), this, [this] {
        startRemoteControl();
    });

    auto *ctrl = menuBar()->addMenu(QStringLiteral("控制(C)"));
    ctrl->addAction(QStringLiteral("黑屏肃静"), this, [this] {
        sendCmd(obj(QStringLiteral("black"),
                    QJsonObject{{QStringLiteral("on"), true},
                                {QStringLiteral("text"), QStringLiteral("请保持安静")}}));
    });
    ctrl->addAction(QStringLiteral("解除黑屏"), this, [this] {
        sendCmd(obj(QStringLiteral("black"), QJsonObject{{QStringLiteral("on"), false}}));
    });
    ctrl->addSeparator();
    ctrl->addAction(QStringLiteral("静音"), this, [this] {
        sendCmd(obj(QStringLiteral("mute"), QJsonObject{{QStringLiteral("on"), true}}));
    });
    ctrl->addAction(QStringLiteral("取消静音"), this, [this] {
        sendCmd(obj(QStringLiteral("mute"), QJsonObject{{QStringLiteral("on"), false}}));
    });
    ctrl->addSeparator();
    ctrl->addAction(QStringLiteral("远程关机"), this, [this] { sendPower(QStringLiteral("shutdown")); });
    ctrl->addAction(QStringLiteral("远程重启"), this, [this] { sendPower(QStringLiteral("reboot")); });

    auto *sys = menuBar()->addMenu(QStringLiteral("系统(S)"));
    sys->addAction(QStringLiteral("策略管理"), this, [this] { m_stack->setCurrentIndex(PagePolicy); });
    sys->addAction(QStringLiteral("课程报告"), this, [this] {
        m_report->refresh();
        m_stack->setCurrentIndex(PageReport);
    });

    auto *tools = menuBar()->addMenu(QStringLiteral("工具(T)"));
    tools->addAction(QStringLiteral("发送消息"), this, &MainWindow::sendChatDialog);
    tools->addAction(QStringLiteral("共享白板"), this, [this] { m_stack->setCurrentIndex(PageBoard); });

    auto *help = menuBar()->addMenu(QStringLiteral("帮助(H)"));
    help->addAction(QStringLiteral("关于天眼"), this, [this] {
        QMessageBox::about(this, QStringLiteral("关于天眼电子教室"),
                           QStringLiteral("<b>天眼电子教室</b><br/>%1<br/><br/>"
                                          "Go 内核 + Qt 6 原生外壳<br/>"
                                          "内核地址：%2")
                               .arg(m_api->info().version.isEmpty() ? QStringLiteral("dev")
                                                                    : m_api->info().version,
                                    m_api->info().net));
    });
}

// ---------- top toolbar ----------

QIcon MainWindow::glyphIcon(const QString &glyph, const QColor &color)
{
    QPixmap pm(30, 30);
    pm.fill(Qt::transparent);
    QPainter p(&pm);
    p.setRenderHint(QPainter::Antialiasing, true);
    p.setPen(Qt::NoPen);
    p.setBrush(color);
    p.drawRoundedRect(QRectF(1, 1, 28, 28), 7, 7);
    QFont f = font();
    f.setPixelSize(15);
    f.setBold(true);
    p.setFont(f);
    p.setPen(Qt::white);
    p.drawText(pm.rect(), Qt::AlignCenter, glyph);
    return QIcon(pm);
}

void MainWindow::buildToolbar()
{
    auto *tb = new QToolBar(QStringLiteral("功能"), this);
    tb->setObjectName(QStringLiteral("TopToolbar"));
    tb->setMovable(false);
    tb->setFloatable(false);
    tb->setIconSize(QSize(30, 30));
    tb->setToolButtonStyle(Qt::ToolButtonTextUnderIcon);
    addToolBar(Qt::TopToolBarArea, tb);

    auto add = [&](const QString &glyph, const QString &text, const QColor &color,
                   std::function<void()> fn, const QString &tip = QString()) {
        QAction *a = tb->addAction(glyphIcon(glyph, color), text);
        a->setToolTip(tip.isEmpty() ? text : tip);
        if (fn)
            connect(a, &QAction::triggered, this, [fn] { fn(); });
        else
            a->setEnabled(false);
        return a;
    };
    auto unavailable = [&](const QString &glyph, const QString &text, const QColor &color,
                           const QString &why) {
        return add(glyph, text, color, nullptr, why);
    };

    m_demoAction = add(QStringLiteral("▣"), QStringLiteral("屏幕广播"), theme::Blue,
                       [this] { toggleDemo(!m_demoAction->isChecked()); },
                       QStringLiteral("把教师屏幕广播给全体学生"));
    m_demoAction->setCheckable(true);

    m_cinemaAction = add(QStringLiteral("▶"), QStringLiteral("网络影院"), QColor(235, 120, 60),
                         [this] { toggleCinema(); },
                         QStringLiteral("让全体学生用浏览器打开同一视频地址，再次点击结束"));
    m_cinemaAction->setCheckable(true);
    m_audioAction = add(QStringLiteral("◉"), QStringLiteral("语音广播"), QColor(30, 170, 200),
                        [this] { sendAudioBroadcast(m_audioAction->isChecked()); },
                        QStringLiteral("向全体学生广播本机麦克风的语音，再次点击结束"));
    m_audioAction->setCheckable(true);
    add(QStringLiteral("▤"), QStringLiteral("学生演示"), QColor(60, 150, 230),
        [this] { startStudentDemo(); }, QStringLiteral("把选中学生的屏幕转播给全班"));
    add(QStringLiteral("◎"), QStringLiteral("监督控制"), QColor(70, 130, 220), [this] {
        startRemoteControl();
    }, QStringLiteral("全屏查看并遥控选中学生"));
    add(QStringLiteral("✥"), QStringLiteral("全体遥控"), QColor(80, 160, 210),
        [this] { startRemoteControl(); },
        QStringLiteral("打开选中学生的全屏画面，在本窗口操作即可遥控该学生机"));
    add(QStringLiteral("⇪"), QStringLiteral("文件分发"), theme::Green, [this] {
        m_stack->setCurrentIndex(PageFileDist);
    });
    add(QStringLiteral("⇩"), QStringLiteral("文件提交"), QColor(90, 170, 100), [this] {
        m_stack->setCurrentIndex(PageFileRecv);
    });
    add(QStringLiteral("▥"), QStringLiteral("文件收集"), QColor(240, 170, 50), [this] {
        m_stack->setCurrentIndex(PageFileRecv);
    });
    add(QStringLiteral("▧"), QStringLiteral("文件共享"), QColor(235, 185, 60), [this] {
        m_stack->setCurrentIndex(PageFileShare);
    });
    add(QStringLiteral("✋"), QStringLiteral("互动"), QColor(230, 120, 160),
        [this] { sendChatDialog(); });
    add(QStringLiteral("✎"), QStringLiteral("考试"), QColor(120, 130, 210), [this] {
        m_stack->setCurrentIndex(PageExam);
    });
    unavailable(QStringLiteral("◇"), QStringLiteral("讨论"), QColor(150, 120, 210),
                QStringLiteral("分组讨论需要学生端分屏通道，下一版本提供"));
    add(QStringLiteral("▦"), QStringLiteral("共享白板"), QColor(60, 190, 180), [this] {
        m_stack->setCurrentIndex(PageBoard);
    });
    add(QStringLiteral("⌘"), QStringLiteral("远程命令"), QColor(70, 90, 120),
        [this] { openRemoteCommandDialog(); },
        QStringLiteral("在选中学生机上打开白名单程序（记事本/计算器/资源管理器等）"));
    add(QStringLiteral("⚙"), QStringLiteral("远程设置"), QColor(90, 100, 120),
        [this] { openRemoteSettingsDialog(); },
        QStringLiteral("批量下发音量/静音/联网/输入锁设置"));
    add(QStringLiteral("▦"), QStringLiteral("班级管理"), QColor(60, 120, 190), [this] {
        m_stack->setCurrentIndex(PagePolicy);
    });
}

// ---------- left sidebar ----------

void MainWindow::buildSidebar()
{
    auto *side = new QToolBar(QStringLiteral("功能导航"), this);
    side->setObjectName(QStringLiteral("SideBar"));
    side->setMovable(false);
    side->setFloatable(false);
    side->setOrientation(Qt::Vertical);
    side->setIconSize(QSize(24, 24));
    side->setToolButtonStyle(Qt::ToolButtonTextUnderIcon);
    side->setMinimumWidth(64);
    side->setMaximumWidth(72);
    addToolBar(Qt::LeftToolBarArea, side);

    struct Item {
        QString glyph;
        QString label;
        QColor color;
    };
    const QVector<Item> items = {
        {QStringLiteral("♟"), QStringLiteral("学生列表"), QColor(90, 120, 170)},
        {QStringLiteral("⇪"), QStringLiteral("文件分发"), theme::Green},
        {QStringLiteral("⇩"), QStringLiteral("文件提交"), QColor(90, 170, 100)},
        {QStringLiteral("▧"), QStringLiteral("文件共享"), QColor(235, 185, 60)},
        {QStringLiteral("⚙"), QStringLiteral("策略管理"), QColor(90, 100, 120)},
        {QStringLiteral("▤"), QStringLiteral("课程报告"), QColor(70, 130, 220)},
        {QStringLiteral("✎"), QStringLiteral("考试"), QColor(120, 130, 210)},
        {QStringLiteral("▦"), QStringLiteral("共享白板"), QColor(60, 190, 180)},
    };

    m_sideGroup = new QActionGroup(this);
    m_sideGroup->setExclusive(true);

    for (int i = 0; i < items.size(); ++i) {
        const Item &it = items[i];
        auto *a = new QAction(glyphIcon(it.glyph, it.color), it.label, this);
        a->setCheckable(true);
        a->setToolTip(it.label);
        if (i == PageStudents)
            a->setChecked(true);
        m_sideGroup->addAction(a);
        side->addAction(a);
        connect(a, &QAction::triggered, this, [this, i] {
            m_stack->setCurrentIndex(i);
            if (i == PageReport)
                m_report->refresh();
            if (i >= PageFileDist && i <= PageFileShare)
                m_filesDist->refreshTargets();
        });
    }
}

// ---------- control center ----------

void MainWindow::buildControlCenter()
{
    m_dock = new QDockWidget(QStringLiteral("控制中心"), this);
    m_dock->setObjectName(QStringLiteral("CtrlDock"));
    m_dock->setAllowedAreas(Qt::RightDockWidgetArea);
    m_dock->setFeatures(QDockWidget::DockWidgetMovable | QDockWidget::DockWidgetFloatable);
    m_dock->setMinimumWidth(264);

    auto *panel = new QWidget(m_dock);
    auto *lay = new QVBoxLayout(panel);
    lay->setContentsMargins(0, 6, 0, 8);
    lay->setSpacing(2);

    auto row = [&](const QString &label, std::function<void()> on, std::function<void()> off) {
        auto *w = new QWidget(panel);
        auto *h = new QHBoxLayout(w);
        h->setContentsMargins(12, 4, 10, 4);
        h->setSpacing(6);
        auto *l = new QLabel(label, w);
        l->setStyleSheet(QStringLiteral("font-weight:600;"));
        h->addWidget(l, 1);
        auto mk = [&](const QString &text, const QColor &color, std::function<void()> fn) {
            auto *b = new QPushButton(text, w);
            b->setFixedSize(26, 26);
            b->setCursor(Qt::PointingHandCursor);
            b->setStyleSheet(
                QStringLiteral("QPushButton{border-radius:13px;border:1px solid %1;color:%1;"
                               "background:#F7F9FC;font-weight:700;font-size:12px;}"
                               "QPushButton:hover{background:%1;color:#FFFFFF;}")
                    .arg(color.name()));
            connect(b, &QPushButton::clicked, this, [fn] { fn(); });
            return b;
        };
        h->addWidget(mk(QStringLiteral("✓"), theme::Green, on));
        h->addWidget(mk(QStringLiteral("✕"), theme::Red, off));
        lay->addWidget(w);
    };

    row(QStringLiteral("黑屏肃静"),
        [this] { sendCmd(obj(QStringLiteral("black"),
                             QJsonObject{{QStringLiteral("on"), true},
                                         {QStringLiteral("text"), QStringLiteral("请保持安静")}})); },
        [this] { sendCmd(obj(QStringLiteral("black"), QJsonObject{{QStringLiteral("on"), false}})); });

    row(QStringLiteral("联网权限"),
        [this] { sendCmd(obj(QStringLiteral("net"), QJsonObject{{QStringLiteral("allow"), true}})); },
        [this] { sendCmd(obj(QStringLiteral("net"), QJsonObject{{QStringLiteral("allow"), false}})); });

    row(QStringLiteral("键鼠控制"),
        [this] { sendCmd(obj(QStringLiteral("lock_input"), QJsonObject{{QStringLiteral("on"), false}})); },
        [this] { sendCmd(obj(QStringLiteral("lock_input"), QJsonObject{{QStringLiteral("on"), true}})); });

    row(QStringLiteral("静音"),
        [this] { sendCmd(obj(QStringLiteral("mute"), QJsonObject{{QStringLiteral("on"), false}})); },
        [this] { sendCmd(obj(QStringLiteral("mute"), QJsonObject{{QStringLiteral("on"), true}})); });

    row(QStringLiteral("U盘访问"),
        [this] {
            sendCmd(obj(QStringLiteral("blocklist"),
                        QJsonObject{{QStringLiteral("block_usb_games"), false},
                                    {QStringLiteral("apps"), QJsonArray()},
                                    {QStringLiteral("sites"), QJsonArray()}}));
        },
        [this] {
            sendCmd(obj(QStringLiteral("blocklist"),
                        QJsonObject{{QStringLiteral("block_usb_games"), true},
                                    {QStringLiteral("apps"), QJsonArray()},
                                    {QStringLiteral("sites"), QJsonArray()}}));
        });

    row(QStringLiteral("屏幕广播"),
        [this] { toggleDemo(true); },
        [this] { toggleDemo(false); });

    auto *sep = new QFrame(panel);
    sep->setFrameShape(QFrame::HLine);
    sep->setStyleSheet(QStringLiteral("color:#E4E9F0;"));
    lay->addWidget(sep);

    auto *volTitle = new QLabel(QStringLiteral("扬声器音量"), panel);
    volTitle->setStyleSheet(QStringLiteral("font-weight:600;padding:6px 12px 0 12px;"));
    lay->addWidget(volTitle);

    m_volume = new VolumeSlider(panel);
    m_volume->setContentsMargins(6, 0, 6, 0);
    lay->addWidget(m_volume);
    m_volumeTimer = new QTimer(this);

    auto *volHint = new QLabel(QStringLiteral("拖动滑块线性调节，松开后下发到选中学生"), panel);
    volHint->setStyleSheet(QStringLiteral("color:#6E7682;font-size:10px;padding:0 12px 6px 12px;"));
    volHint->setWordWrap(true);
    lay->addWidget(volHint);

    auto *powerRow = new QWidget(panel);
    auto *pl = new QHBoxLayout(powerRow);
    pl->setContentsMargins(12, 8, 12, 8);
    auto *shutdown = new QPushButton(QStringLiteral("关机"), powerRow);
    auto *reboot = new QPushButton(QStringLiteral("重启"), powerRow);
    connect(shutdown, &QPushButton::clicked, this, [this] { sendPower(QStringLiteral("shutdown")); });
    connect(reboot, &QPushButton::clicked, this, [this] { sendPower(QStringLiteral("reboot")); });
    pl->addWidget(shutdown);
    pl->addWidget(reboot);
    lay->addWidget(powerRow);

    auto *collapse = new QPushButton(QStringLiteral("折叠面板"), panel);
    connect(collapse, &QPushButton::clicked, this, [this] { m_dock->hide(); });
    auto *cl = new QHBoxLayout;
    cl->setContentsMargins(12, 0, 12, 0);
    cl->addWidget(collapse);
    lay->addLayout(cl);

    lay->addStretch(1);
    m_dock->setWidget(panel);
    addDockWidget(Qt::RightDockWidgetArea, m_dock);
}

// ---------- status bar ----------

void MainWindow::buildStatusBar()
{
    m_lblConn = new QLabel(QStringLiteral("连接中…"), this);
    m_lblCount = new QLabel(QStringLiteral("在线 0 / 共 0"), this);
    m_lblNet = new QLabel(QStringLiteral("网络检测中…"), this);
    m_lblVer = new QLabel(QStringLiteral("dev"), this);
    statusBar()->addWidget(m_lblConn);
    statusBar()->addWidget(m_lblCount);
    statusBar()->addPermanentWidget(m_lblNet);
    statusBar()->addPermanentWidget(m_lblVer);
}

// ---------- state ----------

void MainWindow::applyFilter()
{
    if (!m_grid)
        return;
    const QString group = m_groupBox && m_groupBox->currentIndex() > 0
                              ? m_groupBox->currentText()
                              : QString();
    const QString q = m_search ? m_search->text().trimmed().toLower() : QString();
    const int sort = m_sortBox ? m_sortBox->currentIndex() : 0;

    QVector<Student> out;
    out.reserve(m_roster.size());
    for (const Student &s : m_roster) {
        if (!group.isEmpty() && s.group != group)
            continue;
        if (!q.isEmpty() && !s.name.toLower().contains(q) && !s.ip.toLower().contains(q) &&
            !s.studentId.toLower().contains(q))
            continue;
        out.push_back(s);
    }
    std::sort(out.begin(), out.end(), [sort](const Student &a, const Student &b) {
        switch (sort) {
        case 1:
            return a.ip < b.ip;
        case 2:
            return a.studentId < b.studentId;
        default:
            return a.name < b.name;
        }
    });
    m_grid->setRoster(out);
    m_grid->setSelected(m_api->selected());
}

void MainWindow::refreshViews()
{
    m_roster = m_api->roster();

    // 分组下拉：只在集合变化时重建，保留当前选择。
    if (m_groupBox) {
        QStringList groups;
        for (const Student &s : m_roster)
            if (!s.group.isEmpty() && !groups.contains(s.group))
                groups << s.group;
        groups.sort();
        if (groups != m_groups) {
            m_groups = groups;
            const QString keep = m_groupBox->currentText();
            QSignalBlocker block(m_groupBox);
            m_groupBox->clear();
            m_groupBox->addItem(QStringLiteral("所有成员"));
            m_groupBox->addItems(m_groups);
            const int idx = m_groupBox->findText(keep);
            m_groupBox->setCurrentIndex(idx > 0 ? idx : 0);
        }
    }

    applyFilter();
    m_report->refresh();
    m_filesDist->refreshTargets();
    m_filesRecv->refreshTargets();
    m_filesShare->refreshTargets();
    updateStatus();
}

void MainWindow::updateTitle()
{
    const ServerInfo &info = m_api->info();
    QString title = QStringLiteral("天眼电子教室");
    if (!info.version.isEmpty())
        title += QStringLiteral(" ") + info.version;
    if (!info.net.isEmpty())
        title += QStringLiteral(" — ") + info.net;
    setWindowTitle(title);
}

void MainWindow::updateStatus()
{
    if (m_lblConn) {
        const bool up = m_api->connected();
        m_lblConn->setText(up ? QStringLiteral("● 已连接") : QStringLiteral("● 未连接"));
        m_lblConn->setStyleSheet(up ? QStringLiteral("color:#26B05C;") : QStringLiteral("color:#E24444;"));
    }
    if (m_lblCount) {
        m_lblCount->setText(QStringLiteral("在线 %1 / 共 %2 · 已选 %3")
                                .arg(m_api->onlineCount())
                                .arg(m_api->roster().size())
                                .arg(m_api->selected().size()));
    }
    if (m_lblNet) {
        const ServerInfo &info = m_api->info();
        QString net = info.net;
        if (net.isEmpty())
            net = QStringLiteral("网络检测中…");
        m_lblNet->setText(net);
        m_lblNet->setToolTip(QStringLiteral("内核报告的每条有线/无线链路：%1").arg(net));
    }
    if (m_lblVer) {
        const ServerInfo &info = m_api->info();
        m_lblVer->setText(info.version.isEmpty() ? QStringLiteral("dev") : info.version);
        if (info.prerelease)
            m_lblVer->setStyleSheet(QStringLiteral("color:#E6A028;font-weight:600;"));
        else
            m_lblVer->setStyleSheet(QStringLiteral("color:#26B05C;font-weight:600;"));
    }
}

void MainWindow::showToast(const QString &text)
{
    statusBar()->showMessage(text, 6000);
}

// ---------- commands ----------

void MainWindow::sendCmd(const QJsonObject &cmd)
{
    m_api->sendCommand(cmd, m_api->selected());
}

void MainWindow::startRemoteControl()
{
    const QStringList sel = m_api->selected();
    if (sel.isEmpty()) {
        showToast(QStringLiteral("请先选择一台学生机"));
        return;
    }
    const QString id = sel.first();
    QString name = id;
    for (const Student &s : m_api->roster()) {
        if (s.id == id) {
            name = s.name.isEmpty() ? id : s.name;
            break;
        }
    }
    if (m_remote) {
        m_remote->close();
        m_remote = nullptr;
    }
    m_remote = new RemoteView(m_api, id, name, this);
    connect(m_remote, &RemoteView::closed, this, [this] {
        // Stop the full frame subscription when the remote window goes away.
        if (m_remote) {
            m_api->sendView(m_remote->objectName(), QStringLiteral("off"));
        }
        m_remote = nullptr;
    });
    // Identify the window so the close handler can address the right student.
    m_remote->setObjectName(id);
    m_api->sendView(id, QStringLiteral("full"));
    showToast(QStringLiteral("正在遥控 %1，点击画面即可操作").arg(name));
}

void MainWindow::onFullFrame(const QString &id)
{
    if (!m_remote || m_remote->objectName() != id)
        return;
    m_remote->setFrame(m_api->fullFrame(id));
}

void MainWindow::toggleCinema()
{
    if (m_cinemaAction && m_cinemaAction->isChecked()) {
        bool ok = false;
        const QString url = QInputDialog::getText(
            this, QStringLiteral("网络影院"),
            QStringLiteral("输入视频地址（http/https，全体学生用浏览器打开）："),
            QLineEdit::Normal, QString(), &ok);
        if (!ok || url.trimmed().isEmpty()) {
            if (m_cinemaAction) m_cinemaAction->setChecked(false);
            return;
        }
        m_api->sendCommand(QJsonObject{{QStringLiteral("cinema"),
            QJsonObject{{QStringLiteral("on"), true},
                        {QStringLiteral("url"), url.trimmed()}}}});
        showToast(QStringLiteral("已向全体学生打开影院：") + url.trimmed());
    } else {
        m_api->sendCommand(QJsonObject{{QStringLiteral("cinema"),
            QJsonObject{{QStringLiteral("on"), false}}}});
        showToast(QStringLiteral("已结束网络影院"));
    }
}

void MainWindow::sendAudioBroadcast(bool on)
{
    m_api->sendCommand(QJsonObject{{QStringLiteral("audio"),
        QJsonObject{{QStringLiteral("on"), on}}}});
    if (m_audioAction) m_audioAction->setChecked(on);
    showToast(on ? QStringLiteral("语音广播已开始（需学生机安装 ffplay）")
                 : QStringLiteral("语音广播已结束"));
}

void MainWindow::openRemoteCommandDialog()
{
    if (m_api->selected().isEmpty()) {
        showToast(QStringLiteral("请先选择学生机"));
        return;
    }
    const QStringList programs = {QStringLiteral("记事本"), QStringLiteral("计算器"),
                                  QStringLiteral("画图"), QStringLiteral("资源管理器")};
    bool ok = false;
    const QString choice = QInputDialog::getItem(
        this, QStringLiteral("远程命令"), QStringLiteral("在选中学生机打开："),
        programs, 0, false, &ok);
    if (!ok) return;
    QString token;
    if (choice == QStringLiteral("记事本")) token = QStringLiteral("notepad");
    else if (choice == QStringLiteral("计算器")) token = QStringLiteral("calc");
    else if (choice == QStringLiteral("画图")) token = QStringLiteral("mspaint");
    else if (choice == QStringLiteral("资源管理器")) token = QStringLiteral("explorer");
    if (token.isEmpty()) return;
    m_api->sendCommand(QJsonObject{{QStringLiteral("remote_cmd"),
        QJsonObject{{QStringLiteral("target"), token}}}}, m_api->selected());
    showToast(QStringLiteral("已下发：") + choice);
}

void MainWindow::openRemoteSettingsDialog()
{
    if (m_api->selected().isEmpty()) {
        showToast(QStringLiteral("请先选择学生机"));
        return;
    }
    bool ok = false;
    const int vol = QInputDialog::getInt(
        this, QStringLiteral("远程设置"), QStringLiteral("统一音量（0-100，-1 表示不修改）："),
        -1, -1, 100, 1, &ok);
    if (!ok) return;

    QJsonObject settings;
    if (vol >= 0) settings.insert(QStringLiteral("volume"), vol);
    settings.insert(QStringLiteral("allow_net"), true);
    settings.insert(QStringLiteral("lock_input"), false);
    m_api->sendCommand(QJsonObject{{QStringLiteral("remote_settings"), settings}},
                       m_api->selected());
    showToast(vol >= 0 ? QStringLiteral("已下发设置，音量 ") + QString::number(vol)
                       : QStringLiteral("已下发设置：恢复联网并解除输入锁"));
}

void MainWindow::toggleDemo(bool on)
{
    m_api->sendCommand(obj(QStringLiteral("demo"),
                           QJsonObject{{QStringLiteral("on"), on},
                                       {QStringLiteral("fullscreen"), true},
                                       {QStringLiteral("source"), QStringLiteral("teacher")}}));
    if (m_demoAction)
        m_demoAction->setChecked(on);
    showToast(on ? QStringLiteral("已开始屏幕广播") : QStringLiteral("已结束屏幕广播"));
}

void MainWindow::startStudentDemo()
{
    const QStringList sel = m_api->selected();
    if (sel.isEmpty()) {
        showToast(QStringLiteral("请先选择一台学生机，再发起学生演示"));
        return;
    }
    m_api->sendCommand(obj(QStringLiteral("demo"),
                           QJsonObject{{QStringLiteral("on"), true},
                                       {QStringLiteral("fullscreen"), true},
                                       {QStringLiteral("source"), sel.first()}}));
    showToast(QStringLiteral("已请求学生演示，等待学生端确认"));
}

void MainWindow::sendChatDialog()
{
    bool ok = false;
    const QString text = QInputDialog::getMultiLineText(this, QStringLiteral("发送消息"),
                                                        QStringLiteral("内容将发送给选中学生（未选中则全体）："),
                                                        QString(), &ok);
    if (!ok || text.trimmed().isEmpty())
        return;
    sendCmd(obj(QStringLiteral("chat"), QJsonObject{{QStringLiteral("text"), text.trimmed()}}));
    showToast(QStringLiteral("消息已发送"));
}

void MainWindow::sendPower(const QString &action)
{
    const QString label = action == QLatin1String("shutdown") ? QStringLiteral("关机")
                                                              : QStringLiteral("重启");
    const int sel = m_api->selected().size();
    const QString target = sel > 0 ? QStringLiteral("选中的 %1 台学生机").arg(sel)
                                   : QStringLiteral("全部在线学生");
    if (QMessageBox::question(this, QStringLiteral("远程%1").arg(label),
                              QStringLiteral("确认对%1执行【%2】？").arg(target, label),
                              QMessageBox::Yes | QMessageBox::No, QMessageBox::No) != QMessageBox::Yes)
        return;
    sendCmd(obj(QStringLiteral("power"),
                QJsonObject{{QStringLiteral("action"), action}, {QStringLiteral("delay"), 0}}));
    showToast(QStringLiteral("已下发%1命令").arg(label));
}
