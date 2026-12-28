import { useEffect, useState } from 'react';
import './App.css';
import axios from 'axios';

// APIのレスポンスの型 (type of the API response)
type BlogListResponse = {
    statusText: string;
    msg: string;
    blog_records: Record<string, unknown>[];
};

function App() {
    // 記事一覧を保持する (hold the blog list)
    const [blogs, setBlogs] = useState<BlogListResponse['blog_records']>([]);

    useEffect(() => {
        // 記事一覧を取得する (fetch the blog list)
        const fetchData = async () => {
            try {
                const response = await axios.get<BlogListResponse>('http://localhost:8000/');
                setBlogs(response.data.blog_records);
            } catch (error) {
                // エラーを出力する (log the error)
                if (axios.isAxiosError(error)) {
                    console.log(error.response ?? error.message);
                } else {
                    console.log(error);
                }
            }
        };

        fetchData();
    }, []);

    return (
        <div>
            <h1>React Application with Go Fiber Backend</h1>
            {/* 記事を表示する (display the blogs) */}
            {blogs.map((blog, index) => (
                <pre key={index}>{JSON.stringify(blog, null, 2)}</pre>
            ))}
        </div>
    );
}

export default App;