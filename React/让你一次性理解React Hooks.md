> **现代 React 补充说明**：
> Hooks 自 React 16.8 引入以来，**函数组件 + Hooks 已经成为现代 React 的主流写法**。不过需要注意两点：① `useEffect` 并不是简单的“生命周期替代品”，它更应该理解为**与外部系统同步**的机制；② 错误边界（Error Boundaries）等极少数能力目前在官方 API 中仍需依赖类组件（或使用 `react-error-boundary` 等库）。

### 为什么大家都喜欢 Hooks？

你还在为该使用无状态组件（Function）还是有状态组件（Class）而烦恼吗？——有了 Hooks，绝大多数场景都可以用函数组件完成。

你还在为搞不清楚该在哪个生命周期钩子函数里写逻辑而烦恼吗？——有了 Hooks，相关逻辑可以按功能组织在一起，而不必拆散在多个生命周期里。

你还在为组件中 `this` 指向而晕头转向吗？——函数组件没有 `this`，心智负担小了很多。

### 一个最简单的 Hooks

首先让我们看一下一个简单的有状态类组件：
```jsx
class Example extends React.Component {
  constructor(props) {
    super(props);
    this.state = {
      count: 0
    };
  }
  render() {
    return (
      <div>
        <p>You clicked {this.state.count} times</p>
        <button onClick={() => this.setState({ count: this.state.count + 1 })}>
          Click me
        </button>
      </div>
    );
  }
}
```

我们再来看看 Hooks 的版本：
```jsx
import { useState } from 'react';

function Example() {
  const [count, setCount] = useState(0);
  return (
    <div>
      <p>You clicked {count} times</p>
      <button onClick={() => setCount(count + 1)}>
        Click me
      </button>
    </div>
  );
}
```

可以看到，`Example` 是一个普通的函数，但它拥有了自己的状态（`count`）和更新状态的能力（`setCount`），这正是因为调用了 `useState` 这个 Hook。

除了 `useState` 之外，还有很多常用 Hook，比如 `useEffect`（处理副作用、与外部系统同步）、`useContext`（读取上下文）等。

Hooks 本质上就是一类特殊的函数（按约定以 `use` 开头），它们可以为函数组件接入状态、副作用、上下文等能力，同时避免了早期 Mixins 带来的隐式依赖与命名冲突问题。

### React 为什么要推出 Hooks？

#### 想要复用有状态的逻辑太麻烦了

React 的核心思想是将页面拆成独立、可复用的组件，并用自上而下的单向数据流串联起来。但在大型项目中，类组件往往包含状态和副作用，复用“带状态的逻辑”会变得非常麻烦。

在此之前，社区和官方主要靠 **渲染属性（Render Props）** 和 **高阶组件（Higher-Order Components，HOC）** 来解决这个问题。

渲染属性指的是使用一个值为函数的 prop 来传递需要动态渲染的内容。例如下面的 `DataProvider` 封装了状态逻辑，而 `Cat` 只是一个单纯的展示型组件：

```jsx
import Cat from 'components/cat';

class DataProvider extends React.Component {
  constructor(props) {
    super(props);
    this.state = {
      target: 'zac'
    };
  }

  render() {
    return (
      <div>
        {this.props.render(this.state)}
      </div>
    );
  }
}

<DataProvider render={data => (
  <Cat target={data.target} />
)} />
```

虽然这个模式叫做 Render Props，但并不是非要用一个叫 `render` 的 prop 不可，习惯上大家也常写成 `children` 函数的形式：
```jsx
<DataProvider>
  {data => (
    <Cat target={data.target} />
  )}
</DataProvider>
```

高阶组件（HOC）也很好理解：它本质上是一个接收组件作为参数、经过包装后返回新组件的函数。下面的 `withUser` 就是一个高阶组件，它为目标组件注入了用户信息：

```jsx
const withUser = WrappedComponent => {
  return props => {
    const user = sessionStorage.getItem('user');
    return <WrappedComponent user={user} {...props} />;
  };
};

const UserPage = props => (
  <div className="user-container">
    <p>My name is {props.user}</p>
  </div>
);

export default withUser(UserPage);
```

以上两种模式在早期确实很有用，很多库（如早期的 React Router、React Redux `connect`）都采用过。但它们的明显缺点是**会增加组件树的嵌套层级**（俗称“嵌套地狱”），打开 DevTools 一眼就能看到层层包裹的组件。

而 Hooks 允许你把可复用的状态逻辑直接抽成**自定义 Hook**（如 `useUser()`），哪个组件需要就在内部直接调用，既没有多余的组件嵌套，逻辑也更直观易维护。









