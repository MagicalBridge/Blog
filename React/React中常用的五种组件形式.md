## React 中常用的五种组件形式

> **现代 React 补充说明**：
> 本文写于 React Hooks 普及之前，文中的 `React.createClass`（已在 React 16 移除）、`componentWillMount`（已过时为 `UNSAFE_componentWillMount`）等均属于历史写法。在现代 React（18/19）中，**函数组件 + Hooks（及自定义 Hook）**已经取代了大部分类组件、HOC 和 Render Props 场景；但“展示与逻辑分离”“组合优于继承”的设计思想依然通用。

目前前端开发的主流技术都往组件化方向发展，而在 React 中，常见的组件组织形式又可以分为哪几类呢？

### 无状态组件

无状态组件（Stateless Component）是最基础的组件形式，没有内部状态，主要负责根据 `props` 渲染 UI，复用性最强（如按钮、标签等基础组件）。

```jsx
const MyComponent = (props) => {
  return (
    <div>
      {/* use props */}
    </div>
  );
};
```

在早期 React 中，如果需要状态或生命周期，就得把函数组件改成 `class Component`；而在 React 16.8 引入 Hooks 之后，函数组件同样可以拥有状态和副作用，不再局限于“无状态展示”。

### 有状态组件
在组件内部包含状态（`state`），且状态随事件或外部数据发生改变时，这就构成了有状态组件（Stateful Component）。在类组件写法中，它通常会配合生命周期方法（lifecycle）使用：

```jsx
class StatefulComponent extends Component {
  constructor(props) {
    super(props);
    this.state = {
      // 定义状态
    };
  }

  componentDidMount() {
    // do something
  }

  render() {
    return (
      // render
      null
    );
  }
}
```

### 容器组件
在项目实践中，数据通常通过网络请求获取，并且需要进一步处理。为了使组件职责更加单一，社区引入了容器组件（Container Component）的概念：把数据获取与处理逻辑放在容器组件中，展示组件只负责渲染 UI。

```jsx
// 现代函数组件写法（早期 React 中常见 React.createClass，已在 React 16 移除）
function UserListContainer() {
  const [users, setUsers] = React.useState([]);

  React.useEffect(() => {
    axios.get('/path/to/user-api').then((response) => {
      setUsers(response.data);
    });
  }, []);

  return <UserList users={users} />;
}
```

这个容器组件只负责获取用户数据，然后以 `props` 的形式传递给 `UserList` 渲染，降低展示组件的耦合度。早期像 React Redux 的 `connect()`、Relay 的 `createContainer()` 等都是类似思路；如今也常用**自定义 Hook** 来承担相同的职责。

### 高阶组件

其实对于一般的小型的项目来说，你只需要用到以上的三种形式的组件方式就可以很好的构造出所需要的应用了，但是当面临复杂的需求的时候，我们往往可以利用高阶组件(Higher-Order Component)编写出可重用性更强的组件。那么什么是高阶组件呢？其实它和高阶函数的概念类似，就是一个会返回组件的组件，或者更加精确它其实是一个会返回组件的函数。就像这样：

```js
const HigherOrderComponent = (WrappedComponent) => {
  return class WrapperComponent extends Component {
    render() {
      //do something with WrappedComponent
    }
  }
}
```

作为一个高阶组件，可以在原有的组件的基础上，对其增加新的功能和行为，我们一般希望编写的组件尽量纯净或者说其中的业务逻辑尽量单一，但是如果各种组件间又需要增加新的功能的时候，如打印日志，获取数据和校验数据等和展示无关的逻辑的时候，这些公共的代码就会被重复写很多遍，因此，我们可以抽象出来一个高阶组件，用以给基础的组件增加这些功能，类似于插件的效果。

一个比较常见的表单校验

```jsx
// 检验规则，表单组件（示例简化）
const FormValidator = (WrappedComponent, validator, trigger) => {
  return class ValidatorWrapper extends Component {
    getTrigger() {
      const originTrigger = this.props[trigger];
      return (event) => {
        // 触发验证机制，更新状态
        // do something ...
        if (originTrigger) originTrigger(event);
      };
    }

    render() {
      const newProps = {
        ...this.props,
        [trigger]: this.getTrigger() // 重新绑定原有触发机制
      };
      return <WrappedComponent {...newProps} />;
    }
  };
};
```

值得提一句，同样是给组件增加新功能的方法，相比于早期已废弃的 `mixins`，高阶组件更加简洁且职责单一。如果混用多个 `mixins`，状态污染和命名冲突很容易发生，也很难看出逻辑来源。

早期部分项目也会配合装饰器语法（Decorator）来书写 HOC（注意标准装饰器语法仍需构建工具支持，且只能修饰类）：

```jsx
function LogDecorator(msg) {
  return (WrappedComponent) => {
    return class LogHoc extends Component {
      render() {
        console.log(msg);
        return <WrappedComponent {...this.props} />;
      }
    };
  };
}
```

### Render Callback 组件
还有一种组件模式是在组件中使用渲染回调的方式，将组件中的渲染逻辑委托给其子组件，就像这样:

```js
import { Component } from "react";

class RenderCallbackCmp extends Component {
  constructor(props) {
    super(props);
    this.state = {
      msg: "hello"
    };
  }

  render() {
    return this.props.children(this.state.msg);
  }
}

const ParentComponent = () =>
  (<RenderCallbackCmp>
    {msg =>
      //use the msg
      <div>
        {msg}
      </div>}
  </RenderCallbackCmp>);
```

父组件获取了内部的渲染逻辑，因此在需要控制渲染机制时可以使用这种组件形式。

## 总结
以上这些组件编写模式基本上可以覆盖目前工作中所需要的模式。在写一些复杂的框架组件的时候，仔细设计和研究组件间的解耦和组合方式，能够使后续的项目可维护性大大增强。
