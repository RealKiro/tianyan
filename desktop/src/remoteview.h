// 全体遥控窗口：显示学生全屏画面，把本机键鼠事件转成内核 input 命令。
// 学生端是否需要授权由学生端策略决定；本窗口只负责采集与转发。
#pragma once

#include <QCloseEvent>
#include <QJsonObject>
#include <QKeyEvent>
#include <QMouseEvent>
#include <QWidget>
#include <QWheelEvent>

class QLabel;
class ApiClient;

class RemoteView : public QWidget {
    Q_OBJECT

public:
    explicit RemoteView(ApiClient *api, const QString &studentId,
                        const QString &studentName, QWidget *parent = nullptr);

    // 由 ApiClient::fullFrameUpdated 驱动，刷新显示的全屏帧。
    void setFrame(const QPixmap &pm);

signals:
    void closed();

protected:
    void mouseMoveEvent(QMouseEvent *e) override;
    void mousePressEvent(QMouseEvent *e) override;
    void mouseReleaseEvent(QMouseEvent *e) override;
    void wheelEvent(QWheelEvent *e) override;
    void keyPressEvent(QKeyEvent *e) override;
    void keyReleaseEvent(QKeyEvent *e) override;
    void closeEvent(QCloseEvent *e) override;
    void resizeEvent(QResizeEvent *e) override;

private:
    // 把窗口内坐标按 pixmap 显示区域换算成学生屏幕的绝对坐标。
    QPoint toStudent(const QPoint &local) const;
    void sendMouse(const QString &btn, bool down, const QPoint &local);
    void sendKey(const QString &code, bool down);

    ApiClient *m_api;
    QString m_id;
    QLabel *m_screen;
    QPixmap m_frame;
    // 学生屏幕物理尺寸（由名册 width/height 提供，0 时用 pixmap 尺寸）。
    int m_sw = 0;
    int m_sh = 0;
};
