// 学生网格：缩略图卡片 + 点击多选。
#pragma once

#include <QFrame>
#include <QGridLayout>
#include <QHash>
#include <QLabel>
#include <QScrollArea>
#include <QVector>

#include "apiclient.h"

class StudentCard : public QFrame {
    Q_OBJECT

public:
    explicit StudentCard(const Student &s, QWidget *parent = nullptr);

    void setStudent(const Student &s);
    void setThumb(const QPixmap &pm);
    void setSelected(bool on);
    QString id() const { return m_id; }

signals:
    void clicked(const QString &id);

protected:
    void mousePressEvent(QMouseEvent *event) override;

private:
    QString m_id;
    QLabel *m_thumb = nullptr;
    QLabel *m_name = nullptr;
    QLabel *m_meta = nullptr;
    QLabel *m_state = nullptr;
    bool m_selected = false;
};

class StudentGrid : public QScrollArea {
    Q_OBJECT

public:
    explicit StudentGrid(QWidget *parent = nullptr);

    void setRoster(const QVector<Student> &students);
    void setThumb(const QString &id, const QPixmap &pm);
    void setSelected(const QStringList &ids);
    QStringList order() const { return m_order; }

signals:
    void cardClicked(const QString &id);

protected:
    void resizeEvent(QResizeEvent *event) override;

private:
    void relayout();

    QWidget *m_canvas = nullptr;
    QGridLayout *m_grid = nullptr;
    QHash<QString, StudentCard *> m_cards;
    QStringList m_order;
    QStringList m_selected;
    int m_columns = 4;
};
