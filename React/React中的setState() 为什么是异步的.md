## 前言
不知道大家有没有过这样的疑问：React 中的 `setState()` 为什么看起来是“异步”的？我一直以为 `setState()` 是同步更新的，直到知道它不会立刻反映在 `this.state` 上才非常困惑，甚至期待 React 能出一个 `setStateSync()` 之类的 API。同样有此困惑的还有 MobX 的作者，他向社区提出这个疑问，并最终得到了 React 官方团队成员 Dan Abramov 的解答——这并不是历史包袱，而是经过深思熟虑的设计。

> **现代 React（18/19）补充说明**：
> 本文最初基于早期类组件（Class Component）的 `setState()` 编写。在 React 18+ 中，使用 `createRoot` 后，**自动批处理（Automatic Batching）**已覆盖所有场景（包括事件处理函数、`Promise`、`setTimeout`、原生事件等），函数组件中的 `useState` 同样遵循批处理机制；如果确实需要强制同步刷新 DOM，官方提供了 `flushSync`（通常不建议滥用）。

## 正文
Dan 在回复中表示，为什么 `setState()` 是异步/批量更新的，这并没有一个唯一的标准答案（obvious answer），每种方案都有权衡，但 React 的设计主要有以下几点考量：

### 一：保证内部的数据一致性

首先，推迟并批量处理重渲染（re-render）对于性能优化非常重要。更重要的是，就算让 `state` 同步更新，`props` 也做不到同步更新，因为只有当父组件重新渲染之后，子组件才能拿到新的 `props`。

现在这样的设计是为了保证 React 提供的对象（`state`、`props`、`refs`）的行为和表现保持一致。Dan 举了一个例子：

假设 `state` 是同步更新的，那么下面的代码可以按照预期工作：

```js
console.log(this.state.value); // 0
this.setState({
  value: this.state.value + 1
});
console.log(this.state.value); // 1
this.setState({
  value: this.state.value + 1
});
console.log(this.state.value); // 2
```

然而，一旦需要把状态提升（Lifting State Up）到父组件，以供多个兄弟组件共享：

```diff
-this.setState({ value: this.state.value + 1 });
+this.props.onIncrement(); // 在父组件中做同样的事
```

如果 `this.state` 同步更新而 `this.props` 异步更新，这类在 React 应用中非常常见的重构就会破坏代码原有的行为。

### 二：启用批处理与并发特性

将多次状态更新合并成一次重渲染，可以显著减少不必要的 DOM 更新与组件渲染；如果需要基于上一次最新状态连续更新，应使用**函数式更新**（无论 `setState` 还是 `useState` 的 `setXxx` 都适用）：

```js
this.setState(prevState => ({ value: prevState.value + 1 }));
this.setState(prevState => ({ value: prevState.value + 1 }));
```

此外，不保证同步立即提交，也为 React 的并发渲染（Concurrent Rendering，如 `startTransition`、优先级调度）预留了调度空间。
