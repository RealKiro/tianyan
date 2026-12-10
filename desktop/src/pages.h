// 左侧八项功能对应的原生页面。
#pragma once

#include <QColor>
#include <QVector>
#include <QWidget>

class ApiClient;
class QCheckBox;
class QLabel;
class QLineEdit;
class QTableWidget;

// 文件分发 / 文件提交 / 文件共享：同一个页面三种模式。
class FilesPage : public QWidget {
    Q_OBJECT

public:
    enum Mode { Distribute, Collect, Share };

    FilesPage(ApiClient *api, Mode mode, QWidget *parent = nullptr);

    void refreshTargets();

private:
    void chooseFile();
    void sendFile();
    void openDataDir();

    ApiClient *m_api;
    Mode m_mode;
    QLineEdit *m_path = nullptr;
    QLabel *m_targets = nullptr;
    QLabel *m_hint = nullptr;
};

// 策略管理：联网权限、键鼠遥控、U 盘访问。
class PolicyPage : public QWidget {
    Q_OBJECT

public:
    explicit PolicyPage(ApiClient *api, QWidget *parent = nullptr);

private:
    void apply();

    ApiClient *m_api;
    QCheckBox *m_internet = nullptr;
    QCheckBox *m_input = nullptr;
    QCheckBox *m_usb = nullptr;
};

// 课程报告：在线时长与状态汇总。
class ReportPage : public QWidget {
    Q_OBJECT

public:
    explicit ReportPage(ApiClient *api, QWidget *parent = nullptr);

    void refresh();

private:
    ApiClient *m_api;
    QTableWidget *m_table = nullptr;
    QLabel *m_summary = nullptr;
};

// 考试：以锁屏承载考试界面，开始/结束一键下发。
class ExamPage : public QWidget {
    Q_OBJECT

public:
    explicit ExamPage(ApiClient *api, QWidget *parent = nullptr);

private:
    void setExam(bool on);

    ApiClient *m_api;
    QLineEdit *m_title = nullptr;
    QLabel *m_status = nullptr;
};

// 共享白板：教师端批注画板，笔画实时广播给全体学生。
class WhiteboardPage : public QWidget {
    Q_OBJECT

public:
    explicit WhiteboardPage(ApiClient *api, QWidget *parent = nullptr);

protected:
    void paintEvent(QPaintEvent *event) override;
    void mousePressEvent(QMouseEvent *event) override;
    void mouseMoveEvent(QMouseEvent *event) override;
    void mouseReleaseEvent(QMouseEvent *event) override;

private:
    struct Stroke {
        QColor color;
        int width = 3;
        QVector<QPointF> points;
    };

    void broadcastStroke(const Stroke &s);
    QRect canvasRect() const;

    ApiClient *m_api = nullptr;
    QVector<Stroke> m_strokes;
    QColor m_color{32, 38, 48};
    int m_width = 3;
    bool m_drawing = false;
    int m_seq = 0;
};
