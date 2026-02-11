import { useState } from 'react';
import Auth from './components/Auth';
import Dashboard from './pages/Dashboard';

function App() {
  const [token, setToken] = useState<string | null>(localStorage.getItem('token'));
  const [user, setUser] = useState<any | null>(JSON.parse(localStorage.getItem('user') || 'null'));

  const handleLogin = (newToken: string, newUser: any) => {
    setToken(newToken);
    setUser(newUser);
    localStorage.setItem('token', newToken);
    localStorage.setItem('user', JSON.stringify(newUser));
  };

  if (!token || !user) {
    return <Auth onLogin={handleLogin} />;
  }

  return <Dashboard user={user} token={token} />;
}

export default App;
