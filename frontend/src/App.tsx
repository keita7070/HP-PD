import {Route, Routes} from 'react-router'
import HomePage from './HomePage'
import TeacherPage from './TeacherPage'

function App() {
  return(
    <Routes>
      <Route path='/' element={<HomePage />} />
      <Route path='/teachers/:id' element={<TeacherPage />} />
    </Routes>
  )
}

export default App